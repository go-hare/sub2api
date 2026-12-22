package service

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// ReputationStoreApplyRequest describes one atomic score mutation + ledger write.
type ReputationStoreApplyRequest struct {
	UserID            int64
	FallbackScore     int
	Delta             int
	Absolute          *int
	Event             string
	RequestID         string
	AccountID         *int64
	Amount            *float64
	ActorAdminID      *int64
	Reason            string
	Idempotent        bool
	RecordZeroDelta   bool
}

type ReputationStore interface {
	GetUserScore(ctx context.Context, userID int64, fallbackScore int) (int, error)
	GetUserScores(ctx context.Context, userIDs []int64, fallbackScore int) (map[int64]int, error)
	ApplyScoreEvent(ctx context.Context, req ReputationStoreApplyRequest) (before, after int, applied bool, err error)
	ListLogs(ctx context.Context, filter ReputationScoreLogFilter) (*ReputationScoreLogListResult, error)
	CountAccountsByTierID(ctx context.Context, tierID string) (int64, error)
	GetAccountStats(ctx context.Context) (*ReputationAccountStats, error)
}

type reputationScoreCacheEntry struct {
	score     int
	expiresAt time.Time
}

type ReputationService struct {
	mu            sync.RWMutex
	settings      ReputationSettings
	loadedAt      time.Time
	hasLoaded     bool
	settingRepo   SettingRepository
	store         ReputationStore
	cacheTTL      time.Duration
	scoreCacheTTL time.Duration

	scoreMu    sync.RWMutex
	scoreCache map[int64]reputationScoreCacheEntry
}

func NewReputationService(settingRepo SettingRepository, store ReputationStore) *ReputationService {
	return &ReputationService{
		settings:      DefaultReputationSettings(),
		settingRepo:   settingRepo,
		store:         store,
		cacheTTL:      time.Second,
		scoreCacheTTL: 2 * time.Second,
		scoreCache:    make(map[int64]reputationScoreCacheEntry),
	}
}

func (s *ReputationService) GetSettings(ctx context.Context) ReputationSettings {
	if s == nil {
		return DefaultReputationSettings()
	}
	s.mu.RLock()
	if s.hasLoaded && time.Since(s.loadedAt) < s.cacheTTL {
		out := CloneReputationSettings(s.settings)
		s.mu.RUnlock()
		return out
	}
	s.mu.RUnlock()
	return s.refresh(ctx)
}

func (s *ReputationService) Enabled(ctx context.Context) bool {
	return s.GetSettings(ctx).Enabled
}

func (s *ReputationService) refresh(ctx context.Context) ReputationSettings {
	if s == nil || s.settingRepo == nil {
		return DefaultReputationSettings()
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyReputationConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			defaults := DefaultReputationSettings()
			s.mu.Lock()
			s.settings = defaults
			s.loadedAt = time.Now()
			s.hasLoaded = true
			out := CloneReputationSettings(s.settings)
			s.mu.Unlock()
			return out
		}
		// Transient DB error or canceled request context: keep last known settings (fail-closed, never flip Enabled to false).
		slog.Warn("reputation.refresh_settings_failed", "error", err)
		s.mu.RLock()
		out := CloneReputationSettings(s.settings)
		s.mu.RUnlock()
		return out
	}
	parsed := ParseReputationSettings(raw)
	s.mu.Lock()
	s.settings = parsed
	s.loadedAt = time.Now()
	s.hasLoaded = true
	out := CloneReputationSettings(s.settings)
	s.mu.Unlock()
	return out
}

func (s *ReputationService) Invalidate() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.loadedAt = time.Time{}
	s.mu.Unlock()
}

func (s *ReputationService) clearScoreCache() {
	if s == nil {
		return
	}
	s.scoreMu.Lock()
	s.scoreCache = make(map[int64]reputationScoreCacheEntry)
	s.scoreMu.Unlock()
}

func (s *ReputationService) cachedUserScore(userID int64) (int, bool) {
	if s == nil || s.scoreCacheTTL <= 0 || userID <= 0 {
		return 0, false
	}
	now := time.Now()
	s.scoreMu.RLock()
	entry, ok := s.scoreCache[userID]
	s.scoreMu.RUnlock()
	if !ok || now.After(entry.expiresAt) {
		return 0, false
	}
	return entry.score, true
}

func (s *ReputationService) setCachedUserScore(userID int64, score int) {
	if s == nil || s.scoreCacheTTL <= 0 || userID <= 0 {
		return
	}
	now := time.Now()
	s.scoreMu.Lock()
	if len(s.scoreCache) > 8192 {
		for k, v := range s.scoreCache {
			if now.After(v.expiresAt) {
				delete(s.scoreCache, k)
			}
		}
	}
	s.scoreCache[userID] = reputationScoreCacheEntry{
		score:     ClampReputationScore(score),
		expiresAt: now.Add(s.scoreCacheTTL),
	}
	s.scoreMu.Unlock()
}

func (s *ReputationService) InvalidateUserScore(userID int64) {
	if s == nil || userID <= 0 {
		return
	}
	s.scoreMu.Lock()
	delete(s.scoreCache, userID)
	s.scoreMu.Unlock()
}

func (s *ReputationService) GetUserScore(ctx context.Context, userID int64) (int, error) {
	settings := s.GetSettings(ctx)
	if s == nil || s.store == nil || userID <= 0 {
		return settings.InitialScore, nil
	}
	if cached, ok := s.cachedUserScore(userID); ok {
		return cached, nil
	}
	score, err := s.store.GetUserScore(ctx, userID, settings.InitialScore)
	if err != nil {
		return 0, err
	}
	score = ClampReputationScore(score)
	s.setCachedUserScore(userID, score)
	return score, nil
}

func (s *ReputationService) GetUserScores(ctx context.Context, userIDs []int64) (map[int64]int, error) {
	settings := s.GetSettings(ctx)
	out := make(map[int64]int, len(userIDs))
	if s == nil || s.store == nil || len(userIDs) == 0 {
		for _, id := range userIDs {
			if id > 0 {
				out[id] = settings.InitialScore
			}
		}
		return out, nil
	}
	scores, err := s.store.GetUserScores(ctx, userIDs, settings.InitialScore)
	if err != nil {
		return nil, err
	}
	for id, score := range scores {
		clamped := ClampReputationScore(score)
		out[id] = clamped
		s.setCachedUserScore(id, clamped)
	}
	return out, nil
}

func (s *ReputationService) UpdateSettings(ctx context.Context, incoming ReputationSettings) (ReputationSettings, error) {
	normalized, err := NormalizeReputationSettings(incoming)
	if err != nil {
		return ReputationSettings{}, err
	}
	if s.store != nil {
		current := s.GetSettings(ctx)
		nextIDs := make(map[string]struct{}, len(normalized.Tiers))
		for _, tier := range normalized.Tiers {
			nextIDs[tier.ID] = struct{}{}
		}
		for _, tier := range current.Tiers {
			if _, ok := nextIDs[tier.ID]; ok {
				continue
			}
			count, err := s.store.CountAccountsByTierID(ctx, tier.ID)
			if err != nil {
				return ReputationSettings{}, err
			}
			if count > 0 {
				return ReputationSettings{}, infraerrors.BadRequest("REPUTATION_TIER_IN_USE", "仍有账号占用该档位，无法删除")
			}
		}
	}
	raw, err := MarshalReputationSettings(normalized)
	if err != nil {
		return ReputationSettings{}, err
	}
	if err := s.settingRepo.Set(ctx, SettingKeyReputationConfig, raw); err != nil {
		return ReputationSettings{}, err
	}
	s.mu.Lock()
	s.settings = normalized
	s.loadedAt = time.Now()
	s.hasLoaded = true
	out := CloneReputationSettings(normalized)
	s.mu.Unlock()
	s.clearScoreCache()
	return out, nil
}

func (s *ReputationService) GetAccountStats(ctx context.Context) (*ReputationAccountStats, error) {
	if s == nil || s.store == nil {
		return &ReputationAccountStats{TierCounts: map[string]int64{}}, nil
	}
	stats, err := s.store.GetAccountStats(ctx)
	if err != nil {
		return nil, err
	}
	if stats.TierCounts == nil {
		stats.TierCounts = map[string]int64{}
	}
	return stats, nil
}

func (s *ReputationService) CurrentTier(ctx context.Context, score int) *ReputationTier {
	return FloorReputationTier(s.GetSettings(ctx).Tiers, ClampReputationScore(score))
}

func (s *ReputationService) resolveUserTier(ctx context.Context, userID int64) (*ReputationTier, bool, error) {
	if s == nil {
		return nil, false, nil
	}
	settings := s.GetSettings(ctx)
	if !settings.Enabled || userID <= 0 {
		return nil, false, nil
	}
	if len(settings.Tiers) == 0 {
		return nil, true, ErrNoAvailableAccounts
	}
	score, err := s.GetUserScore(ctx, userID)
	if err != nil {
		return nil, true, err
	}
	tier := FloorReputationTier(settings.Tiers, score)
	if tier == nil {
		return nil, true, ErrNoAvailableAccounts
	}
	return tier, true, nil
}

// FilterAccounts filters candidate accounts down to the user's current score tier.
// When enabled and no candidate matches, returns ErrNoAvailableAccounts.
func (s *ReputationService) FilterAccounts(ctx context.Context, userID int64, accounts []Account) ([]Account, error) {
	tier, active, err := s.resolveUserTier(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !active {
		return accounts, nil
	}
	filtered := FilterAccountsByReputationTier(accounts, tier.ID)
	if len(filtered) == 0 {
		return nil, ErrNoAvailableAccounts
	}
	return filtered, nil
}

// IsAccountAllowed checks whether a single account (e.g. sticky session or previous_response_id)
// belongs to the user's current score tier. Returning false lets callers treat it as a sticky miss
// and re-select from the user's current tier instead of failing immediately.
func (s *ReputationService) IsAccountAllowed(ctx context.Context, userID int64, account *Account) bool {
	tier, active, err := s.resolveUserTier(ctx, userID)
	if !active {
		return true
	}
	if err != nil || tier == nil {
		return false
	}
	return AccountMatchesReputationTier(account, tier.ID)
}

// NormalizeAccountExtraForCreate validates/defaults reputation keys in account.Extra on account creation.
// Even when routing is disabled, explicitly supplied reputation keys are validated to prevent corrupt data.
func (s *ReputationService) NormalizeAccountExtraForCreate(ctx context.Context, extra map[string]any) (map[string]any, error) {
	if s == nil {
		return extra, nil
	}
	settings := s.GetSettings(ctx)
	out := cloneAccountExtraMap(extra)
	_, hasTierKey := out[AccountExtraReputationTierID]
	_, hasScoreKey := out[AccountExtraReputationScoreEnabled]

	if !settings.Enabled {
		if hasTierKey {
			tierID, err := parseReputationTierExtraValue(out)
			if err != nil {
				return nil, err
			}
			if tierID == "" {
				delete(out, AccountExtraReputationTierID)
			} else if ReputationTierByID(settings.Tiers, tierID) == nil {
				return nil, infraerrors.BadRequest("INVALID_REPUTATION_TIER", "档位不存在")
			} else {
				out[AccountExtraReputationTierID] = tierID
			}
		}
		if hasScoreKey {
			if err := normalizeReputationScoreEnabledExtra(out); err != nil {
				return nil, err
			}
		}
		return out, nil
	}

	tierID, err := parseReputationTierExtraValue(out)
	if err != nil {
		return nil, err
	}
	if tierID == "" {
		defaultTier := FloorReputationTier(settings.Tiers, settings.InitialScore)
		if defaultTier == nil {
			return nil, infraerrors.BadRequest("REPUTATION_TIER_REQUIRED", "请选择信誉档位")
		}
		tierID = defaultTier.ID
	} else if ReputationTierByID(settings.Tiers, tierID) == nil {
		return nil, infraerrors.BadRequest("INVALID_REPUTATION_TIER", "档位不存在")
	}
	if out == nil {
		out = make(map[string]any, 2)
	}
	out[AccountExtraReputationTierID] = tierID

	if err := normalizeReputationScoreEnabledExtra(out); err != nil {
		return nil, err
	}
	return out, nil
}

// NormalizeAccountExtraForUpdate validates reputation keys on account update while preserving
// existing values when omitted from the incoming extra payload.
func (s *ReputationService) NormalizeAccountExtraForUpdate(ctx context.Context, existingExtra, incomingExtra map[string]any) (map[string]any, error) {
	if s == nil || incomingExtra == nil {
		return incomingExtra, nil
	}
	settings := s.GetSettings(ctx)
	out := cloneAccountExtraMap(incomingExtra)

	_, hasTierKey := out[AccountExtraReputationTierID]
	_, hasScoreKey := out[AccountExtraReputationScoreEnabled]

	if !settings.Enabled {
		if hasTierKey {
			tierID, err := parseReputationTierExtraValue(out)
			if err != nil {
				return nil, err
			}
			if tierID == "" {
				delete(out, AccountExtraReputationTierID)
			} else if ReputationTierByID(settings.Tiers, tierID) == nil {
				return nil, infraerrors.BadRequest("INVALID_REPUTATION_TIER", "档位不存在")
			} else {
				out[AccountExtraReputationTierID] = tierID
			}
		} else if existingExtra != nil {
			if prev, ok := existingExtra[AccountExtraReputationTierID]; ok {
				out[AccountExtraReputationTierID] = prev
			}
		}
		if hasScoreKey {
			if err := normalizeReputationScoreEnabledExtra(out); err != nil {
				return nil, err
			}
		} else if existingExtra != nil {
			if prev, ok := existingExtra[AccountExtraReputationScoreEnabled]; ok {
				out[AccountExtraReputationScoreEnabled] = prev
			}
		}
		return out, nil
	}

	if hasTierKey {
		tierID, err := parseReputationTierExtraValue(out)
		if err != nil {
			return nil, err
		}
		if tierID == "" {
			return nil, infraerrors.BadRequest("REPUTATION_TIER_REQUIRED", "请选择信誉档位")
		}
		if ReputationTierByID(settings.Tiers, tierID) == nil {
			return nil, infraerrors.BadRequest("INVALID_REPUTATION_TIER", "档位不存在")
		}
		out[AccountExtraReputationTierID] = tierID
	} else if existingExtra != nil {
		if prev, ok := existingExtra[AccountExtraReputationTierID]; ok {
			out[AccountExtraReputationTierID] = prev
		}
	}

	if hasScoreKey {
		if err := normalizeReputationScoreEnabledExtra(out); err != nil {
			return nil, err
		}
	} else if existingExtra != nil {
		if prev, ok := existingExtra[AccountExtraReputationScoreEnabled]; ok {
			out[AccountExtraReputationScoreEnabled] = prev
		}
	}
	return out, nil
}

// NormalizeAccountExtraForBulkUpdate validates reputation keys for bulk/patch account edits.
// Passing nil for reputation_score_enabled explicitly resets it to account-type default (null in JSONB).
func (s *ReputationService) NormalizeAccountExtraForBulkUpdate(ctx context.Context, extra map[string]any) (map[string]any, error) {
	if s == nil || len(extra) == 0 {
		return extra, nil
	}
	out := cloneAccountExtraMap(extra)
	if _, hasTier := out[AccountExtraReputationTierID]; hasTier {
		tierID, err := parseReputationTierExtraValue(out)
		if err != nil {
			return nil, err
		}
		if tierID == "" {
			return nil, infraerrors.BadRequest("REPUTATION_TIER_REQUIRED", "请选择信誉档位")
		}
		if ReputationTierByID(s.GetSettings(ctx).Tiers, tierID) == nil {
			return nil, infraerrors.BadRequest("INVALID_REPUTATION_TIER", "档位不存在")
		}
		out[AccountExtraReputationTierID] = tierID
	}
	if raw, hasScore := out[AccountExtraReputationScoreEnabled]; hasScore {
		if raw != nil {
			if _, ok := raw.(bool); !ok {
				return nil, infraerrors.BadRequest("INVALID_REPUTATION_SCORE_ENABLED", "扣分开关必须为布尔值或空")
			}
		}
	}
	return out, nil
}

func cloneAccountExtraMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	maps.Copy(out, in)
	return out
}

func parseReputationTierExtraValue(extra map[string]any) (string, error) {
	if len(extra) == 0 {
		return "", nil
	}
	raw, ok := extra[AccountExtraReputationTierID]
	if !ok || raw == nil {
		return "", nil
	}
	s, ok := raw.(string)
	if !ok {
		return "", infraerrors.BadRequest("INVALID_REPUTATION_TIER", "信誉档位格式无效")
	}
	return strings.TrimSpace(s), nil
}

func normalizeReputationScoreEnabledExtra(extra map[string]any) error {
	if len(extra) == 0 {
		return nil
	}
	raw, ok := extra[AccountExtraReputationScoreEnabled]
	if !ok {
		return nil
	}
	if raw == nil {
		delete(extra, AccountExtraReputationScoreEnabled)
		return nil
	}
	if _, ok := raw.(bool); !ok {
		return infraerrors.BadRequest("INVALID_REPUTATION_SCORE_ENABLED", "扣分开关必须为布尔值或空")
	}
	return nil
}

func (s *ReputationService) Apply(ctx context.Context, input ReputationApplyInput) {
	if err := s.apply(ctx, input); err != nil {
		slog.Warn("reputation.apply_score_failed", "user_id", input.UserID, "event", input.Event, "error", err)
	}
}

func (s *ReputationService) apply(ctx context.Context, input ReputationApplyInput) error {
	if s == nil || s.store == nil {
		return nil
	}
	settings := s.GetSettings(ctx)
	if !settings.Enabled && input.Event != ReputationEventAdminAdjust {
		return nil
	}
	if input.UserID <= 0 {
		return nil
	}
	if IsReputationSecurityEvent(input.Event) && !AccountReputationScoreEnabled(input.AccountType, input.ScoreEnabled) {
		return nil
	}
	delta, absolute, skip := reputationDelta(settings, input)
	if skip {
		return nil
	}
	recordZero := input.Event == ReputationEventRegister ||
		input.Event == ReputationEventAdminAdjust ||
		(input.Idempotent && strings.TrimSpace(input.RequestID) != "")
	if absolute == nil && delta == 0 && !recordZero {
		return nil
	}
	req := ReputationStoreApplyRequest{
		UserID:          input.UserID,
		FallbackScore:   settings.InitialScore,
		Delta:           delta,
		Absolute:        absolute,
		Event:           input.Event,
		RequestID:       strings.TrimSpace(input.RequestID),
		AccountID:       input.AccountID,
		ActorAdminID:    input.ActorAdminID,
		Reason:          strings.TrimSpace(input.Reason),
		Idempotent:      input.Idempotent && strings.TrimSpace(input.RequestID) != "",
		RecordZeroDelta: recordZero,
	}
	if input.Amount > 0 {
		amount := input.Amount
		req.Amount = &amount
	}
	_, after, applied, err := s.store.ApplyScoreEvent(ctx, req)
	if err != nil {
		return err
	}
	if applied {
		s.setCachedUserScore(input.UserID, after)
	}
	return nil
}

func reputationDelta(settings ReputationSettings, input ReputationApplyInput) (delta int, absolute *int, skip bool) {
	if input.Absolute != nil {
		value := ClampReputationScore(*input.Absolute)
		return 0, &value, false
	}
	rule, ok := settings.Events[input.Event]
	if !ok || !rule.Enabled {
		return 0, nil, true
	}
	switch input.Event {
	case ReputationEventRegister:
		value := ClampReputationScore(settings.InitialScore)
		return 0, &value, false
	case ReputationEventRecharge, ReputationEventRedeemBalance:
		return ReputationThresholdPoints(input.Amount, rule.ThresholdAmount, rule.PointsPerThreshold), nil, false
	default:
		if rule.Delta <= 0 {
			return 0, nil, true
		}
		return -rule.Delta, nil, false
	}
}

func (s *ReputationService) ApplyRegister(ctx context.Context, userID int64) {
	s.Apply(ctx, ReputationApplyInput{UserID: userID, Event: ReputationEventRegister})
}

func (s *ReputationService) ApplyContentAudit(ctx context.Context, userID int64, requestID string) {
	s.Apply(ctx, ReputationApplyInput{UserID: userID, Event: ReputationEventContentAudit, RequestID: requestID})
}

func (s *ReputationService) ApplyStrongSecurity(ctx context.Context, userID int64, requestID string, account *Account, reason string) {
	if account == nil {
		return
	}
	accountID := account.ID
	s.Apply(ctx, ReputationApplyInput{
		UserID:       userID,
		Event:        ResolveReputationSecurityEvent(account.Type),
		RequestID:    requestID,
		AccountID:    &accountID,
		AccountType:  account.Type,
		ScoreEnabled: AccountReputationScoreEnabledOverride(account),
		Reason:       reason,
	})
}

func (s *ReputationService) ApplySafetyRefusal(ctx context.Context, userID int64, requestID string, account *Account, reason string) {
	if account == nil {
		return
	}
	accountID := account.ID
	s.Apply(ctx, ReputationApplyInput{
		UserID:       userID,
		Event:        ReputationEventUpstreamSafetyRefusal,
		RequestID:    requestID,
		AccountID:    &accountID,
		AccountType:  account.Type,
		ScoreEnabled: AccountReputationScoreEnabledOverride(account),
		Reason:       reason,
	})
}

func (s *ReputationService) ApplyRecharge(ctx context.Context, userID int64, payAmount float64, orderID int64) {
	reqID := ""
	if orderID > 0 {
		reqID = "payment:" + int64ToString(orderID)
	}
	s.Apply(ctx, ReputationApplyInput{
		UserID:     userID,
		Event:      ReputationEventRecharge,
		RequestID:  reqID,
		Amount:     payAmount,
		Idempotent: reqID != "",
	})
}

func (s *ReputationService) ApplyRedeemBalance(ctx context.Context, userID int64, amount float64, code string) {
	s.Apply(ctx, ReputationApplyInput{
		UserID: userID,
		Event:  ReputationEventRedeemBalance,
		Amount: amount,
		Reason: strings.TrimSpace(code),
	})
}

func (s *ReputationService) AdminSetScore(ctx context.Context, userID, actorAdminID int64, score int, reason string) (int, error) {
	if s == nil || s.store == nil {
		return 0, infraerrors.ServiceUnavailable("REPUTATION_UNAVAILABLE", "reputation store unavailable")
	}
	if userID <= 0 {
		return 0, infraerrors.BadRequest("INVALID_USER", "invalid user id")
	}
	value := ClampReputationScore(score)
	var actorPtr *int64
	if actorAdminID > 0 {
		id := actorAdminID
		actorPtr = &id
	}
	if err := s.apply(ctx, ReputationApplyInput{
		UserID:       userID,
		Event:        ReputationEventAdminAdjust,
		Absolute:     &value,
		ActorAdminID: actorPtr,
		Reason:       reason,
	}); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return 0, ErrUserNotFound
		}
		return 0, err
	}
	return value, nil
}

func (s *ReputationService) ListLogs(ctx context.Context, filter ReputationScoreLogFilter) (*ReputationScoreLogListResult, error) {
	if s == nil || s.store == nil {
		return &ReputationScoreLogListResult{Items: []ReputationScoreLog{}, Page: 1, Pages: 1}, nil
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	filter.Event = strings.TrimSpace(filter.Event)
	filter.Search = strings.TrimSpace(filter.Search)
	return s.store.ListLogs(ctx, filter)
}

func int64ToString(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
