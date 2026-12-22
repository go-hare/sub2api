package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

type reputationRepository struct {
	sql *sql.DB
}

func NewReputationRepository(sqlDB *sql.DB) service.ReputationStore {
	return &reputationRepository{sql: sqlDB}
}

func (r *reputationRepository) GetUserScore(ctx context.Context, userID int64, fallbackScore int) (int, error) {
	if r == nil || r.sql == nil {
		return service.ReputationMinScore, errors.New("reputation repository unavailable")
	}
	rows, err := r.sql.QueryContext(ctx, `
SELECT COALESCE(ur.score, $2)
FROM users u
LEFT JOIN user_reputation ur ON ur.user_id = u.id
WHERE u.id = $1 AND u.deleted_at IS NULL`, userID, service.ClampReputationScore(fallbackScore))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	if !rows.Next() {
		return 0, service.ErrUserNotFound
	}
	var score int
	if err := rows.Scan(&score); err != nil {
		return 0, err
	}
	return service.ClampReputationScore(score), nil
}

func (r *reputationRepository) GetUserScores(ctx context.Context, userIDs []int64, fallbackScore int) (map[int64]int, error) {
	out := make(map[int64]int, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	if r == nil || r.sql == nil {
		return nil, errors.New("reputation repository unavailable")
	}
	clampedFallback := service.ClampReputationScore(fallbackScore)
	for _, id := range userIDs {
		if id > 0 {
			out[id] = clampedFallback
		}
	}
	rows, err := r.sql.QueryContext(ctx, `
SELECT user_id, score
FROM user_reputation
WHERE user_id = ANY($1)`, pq.Array(userIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var score int
		if err := rows.Scan(&id, &score); err != nil {
			return nil, err
		}
		out[id] = service.ClampReputationScore(score)
	}
	return out, rows.Err()
}

// ApplyScoreEvent atomically updates user_reputation and inserts the ledger row inside one DB transaction.
// For idempotent events (e.g. payment recharge with unique (user_id, event, request_id)), a conflict on
// the ledger insert rolls back the score change so concurrent retries can never double-credit.
func (r *reputationRepository) ApplyScoreEvent(ctx context.Context, req service.ReputationStoreApplyRequest) (int, int, bool, error) {
	if r == nil || r.sql == nil {
		return 0, 0, false, errors.New("reputation repository unavailable")
	}
	tx, err := r.sql.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, false, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO user_reputation (user_id, score)
SELECT id, $2
FROM users
WHERE id = $1 AND deleted_at IS NULL
ON CONFLICT (user_id) DO NOTHING`, req.UserID, service.ClampReputationScore(req.FallbackScore)); err != nil {
		return 0, 0, false, err
	}

	var (
		query string
		args  []any
	)
	if req.Absolute != nil {
		query = `
WITH prev AS (
  SELECT ur.user_id, ur.score
  FROM user_reputation ur
  JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
  WHERE ur.user_id = $1
  FOR UPDATE OF ur
)
UPDATE user_reputation ur
SET score = GREATEST($2, LEAST($3, $4)),
    updated_at = NOW()
FROM prev
WHERE ur.user_id = prev.user_id
RETURNING prev.score, ur.score`
		args = []any{req.UserID, service.ReputationMinScore, service.ReputationMaxScore, service.ClampReputationScore(*req.Absolute)}
	} else {
		query = `
WITH prev AS (
  SELECT ur.user_id, ur.score
  FROM user_reputation ur
  JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
  WHERE ur.user_id = $1
  FOR UPDATE OF ur
)
UPDATE user_reputation ur
SET score = GREATEST($2, LEAST($3, prev.score + $4)),
    updated_at = NOW()
FROM prev
WHERE ur.user_id = prev.user_id
RETURNING prev.score, ur.score`
		args = []any{req.UserID, service.ReputationMinScore, service.ReputationMaxScore, req.Delta}
	}

	var before, after int
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&before, &after); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, false, service.ErrUserNotFound
		}
		return 0, 0, false, err
	}
	before = service.ClampReputationScore(before)
	after = service.ClampReputationScore(after)
	actualDelta := after - before

	if actualDelta == 0 && !req.RecordZeroDelta {
		return before, after, false, nil
	}

	if req.Idempotent && req.RequestID != "" {
		var insertedID int64
		err := tx.QueryRowContext(ctx, `
INSERT INTO reputation_score_logs (
  user_id, event, delta, score_before, score_after,
  request_id, account_id, amount, actor_admin_id, reason
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
ON CONFLICT (user_id, event, request_id) WHERE event = 'recharge' AND request_id <> ''
DO NOTHING
RETURNING id`,
			req.UserID, req.Event, actualDelta, before, after,
			req.RequestID, req.AccountID, req.Amount, req.ActorAdminID, req.Reason).Scan(&insertedID)
		if errors.Is(err, sql.ErrNoRows) {
			// Duplicate idempotent event: roll back score mutation cleanly.
			return before, before, false, nil
		}
		if err != nil {
			return 0, 0, false, err
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO reputation_score_logs (
  user_id, event, delta, score_before, score_after,
  request_id, account_id, amount, actor_admin_id, reason
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			req.UserID, req.Event, actualDelta, before, after,
			req.RequestID, req.AccountID, req.Amount, req.ActorAdminID, req.Reason); err != nil {
			return 0, 0, false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, false, err
	}
	return before, after, true, nil
}

func (r *reputationRepository) ListLogs(ctx context.Context, filter service.ReputationScoreLogFilter) (*service.ReputationScoreLogListResult, error) {
	if r == nil || r.sql == nil {
		return nil, errors.New("reputation repository unavailable")
	}
	where := make([]string, 0, 3)
	args := make([]any, 0, 5)
	idx := 1

	if filter.UserID != nil && *filter.UserID > 0 {
		where = append(where, fmt.Sprintf("l.user_id = $%d", idx))
		args = append(args, *filter.UserID)
		idx++
	}
	if filter.Event != "" {
		where = append(where, fmt.Sprintf("l.event = $%d", idx))
		args = append(args, filter.Event)
		idx++
	}
	if filter.Search != "" {
		pattern := "%" + strings.ToLower(filter.Search) + "%"
		where = append(where, fmt.Sprintf("(LOWER(COALESCE(u.email, '')) LIKE $%d OR LOWER(COALESCE(u.username, '')) LIKE $%d OR CAST(l.user_id AS TEXT) = $%d)", idx, idx, idx+1))
		args = append(args, pattern, filter.Search)
		idx += 2
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	countSQL := fmt.Sprintf(`
SELECT COUNT(*)
FROM reputation_score_logs l
LEFT JOIN users u ON u.id = l.user_id
%s`, whereClause)
	if err := r.sql.QueryRowContext(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	listSQL := fmt.Sprintf(`
SELECT
  l.id,
  l.user_id,
  COALESCE(u.email, ''),
  COALESCE(u.username, ''),
  l.event,
  l.delta,
  l.score_before,
  l.score_after,
  l.request_id,
  l.account_id,
  COALESCE(a.name, ''),
  l.amount,
  l.actor_admin_id,
  COALESCE(au.email, ''),
  l.reason,
  l.created_at
FROM reputation_score_logs l
LEFT JOIN users u ON u.id = l.user_id
LEFT JOIN accounts a ON a.id = l.account_id
LEFT JOIN users au ON au.id = l.actor_admin_id
%s
ORDER BY l.created_at DESC, l.id DESC
LIMIT $%d OFFSET $%d`, whereClause, idx, idx+1)
	listArgs := append(append([]any{}, args...), filter.PageSize, offset)

	rows, err := r.sql.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]service.ReputationScoreLog, 0, filter.PageSize)
	for rows.Next() {
		var (
			item      service.ReputationScoreLog
			accountID sql.NullInt64
			amount    sql.NullFloat64
			actorID   sql.NullInt64
		)
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.UserEmail,
			&item.Username,
			&item.Event,
			&item.Delta,
			&item.ScoreBefore,
			&item.ScoreAfter,
			&item.RequestID,
			&accountID,
			&item.AccountName,
			&amount,
			&actorID,
			&item.ActorAdminEmail,
			&item.Reason,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		if accountID.Valid {
			v := accountID.Int64
			item.AccountID = &v
		}
		if amount.Valid {
			v := amount.Float64
			item.Amount = &v
		}
		if actorID.Valid {
			v := actorID.Int64
			item.ActorAdminID = &v
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pages := int(math.Ceil(float64(total) / float64(filter.PageSize)))
	if pages < 1 {
		pages = 1
	}
	return &service.ReputationScoreLogListResult{
		Items: items,
		Total: total,
		Page:  filter.Page,
		Pages: pages,
	}, nil
}

func (r *reputationRepository) CountAccountsByTierID(ctx context.Context, tierID string) (int64, error) {
	if r == nil || r.sql == nil {
		return 0, errors.New("reputation repository unavailable")
	}
	var count int64
	err := r.sql.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM accounts
WHERE deleted_at IS NULL
  AND (extra->>'reputation_tier_id') = $1`, strings.TrimSpace(tierID)).Scan(&count)
	return count, err
}

func (r *reputationRepository) GetAccountStats(ctx context.Context) (*service.ReputationAccountStats, error) {
	if r == nil || r.sql == nil {
		return nil, errors.New("reputation repository unavailable")
	}
	rows, err := r.sql.QueryContext(ctx, `
SELECT COALESCE(NULLIF(BTRIM(extra->>'reputation_tier_id'), ''), '') AS tier_id, COUNT(*)
FROM accounts
WHERE deleted_at IS NULL
GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := &service.ReputationAccountStats{
		TierCounts: make(map[string]int64),
	}
	for rows.Next() {
		var tierID string
		var count int64
		if err := rows.Scan(&tierID, &count); err != nil {
			return nil, err
		}
		stats.TotalAccounts += count
		if tierID == "" {
			stats.UnboundAccounts += count
		} else {
			stats.TierCounts[tierID] = count
		}
	}
	return stats, rows.Err()
}
