package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	SettingKeyReputationConfig = "reputation_config"

	AccountExtraReputationTierID       = "reputation_tier_id"
	AccountExtraReputationScoreEnabled = "reputation_score_enabled"

	ReputationMinScore = 0
	ReputationMaxScore = 100

	ReputationEventRegister              = "register"
	ReputationEventContentAudit          = "content_audit_block"
	ReputationEventOwnAccountSecurity    = "own_account_security"
	ReputationEventUpstreamSecurity      = "upstream_security"
	ReputationEventUpstreamSafetyRefusal = "upstream_safety_refusal"
	ReputationEventRecharge              = "recharge"
	ReputationEventRedeemBalance         = "redeem_balance"
	ReputationEventAdminAdjust           = "admin_adjust"
)

var reputationBuiltinEvents = []string{
	ReputationEventRegister,
	ReputationEventContentAudit,
	ReputationEventOwnAccountSecurity,
	ReputationEventUpstreamSecurity,
	ReputationEventUpstreamSafetyRefusal,
	ReputationEventRecharge,
	ReputationEventRedeemBalance,
}

// ReputationTier is an admin-defined named score bucket. Accounts bind to ID.
type ReputationTier struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// ReputationEventRule is the per-event scoring rule stored in settings.
type ReputationEventRule struct {
	Enabled            bool    `json:"enabled"`
	Delta              int     `json:"delta"`
	ThresholdAmount    float64 `json:"threshold_amount,omitempty"`
	PointsPerThreshold int     `json:"points_per_threshold,omitempty"`
}

// ReputationSettings is the independent reputation-feature configuration document.
type ReputationSettings struct {
	Enabled      bool                           `json:"enabled"`
	InitialScore int                            `json:"initial_score"`
	Tiers        []ReputationTier               `json:"tiers"`
	Events       map[string]ReputationEventRule `json:"events"`
}

// ReputationAccountStats reports active account binding distribution across tiers.
type ReputationAccountStats struct {
	TotalAccounts   int64            `json:"total_accounts"`
	UnboundAccounts int64            `json:"unbound_accounts"`
	TierCounts      map[string]int64 `json:"tier_counts"`
}

// ReputationScoreLog is one score change ledger entry.
type ReputationScoreLog struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	UserEmail       string     `json:"user_email,omitempty"`
	Username        string     `json:"username,omitempty"`
	Event           string     `json:"event"`
	Delta           int        `json:"delta"`
	ScoreBefore     int        `json:"score_before"`
	ScoreAfter      int        `json:"score_after"`
	RequestID       string     `json:"request_id,omitempty"`
	AccountID       *int64     `json:"account_id,omitempty"`
	AccountName     string     `json:"account_name,omitempty"`
	Amount          *float64   `json:"amount,omitempty"`
	ActorAdminID    *int64     `json:"actor_admin_id,omitempty"`
	ActorAdminEmail string     `json:"actor_admin_email,omitempty"`
	Reason          string     `json:"reason,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// ReputationScoreLogFilter specifies query filters for score change ledger.
type ReputationScoreLogFilter struct {
	UserID   *int64
	Search   string
	Event    string
	Page     int
	PageSize int
}

// ReputationScoreLogListResult holds paginated score logs.
type ReputationScoreLogListResult struct {
	Items []ReputationScoreLog `json:"items"`
	Total int64                `json:"total"`
	Page  int                  `json:"page"`
	Pages int                  `json:"pages"`
}

// ReputationApplyInput describes a single reputation score change event.
type ReputationApplyInput struct {
	UserID       int64
	Event        string
	RequestID    string
	AccountID    *int64
	AccountType  string
	ScoreEnabled *bool
	Amount       float64
	ActorAdminID *int64
	Absolute     *int
	Reason       string
	Idempotent   bool
}

func defaultReputationConfigJSON() string {
	raw, err := MarshalReputationSettings(DefaultReputationSettings())
	if err != nil {
		return "{}"
	}
	return raw
}

func DefaultReputationSettings() ReputationSettings {
	return ReputationSettings{
		Enabled:      false,
		InitialScore: 60,
		Tiers: []ReputationTier{
			{ID: "tier-premium", Name: "优质", Score: 100},
			{ID: "tier-pass", Name: "及格", Score: 60},
			{ID: "tier-watch", Name: "观察", Score: 50},
			{ID: "tier-risk", Name: "风险", Score: 40},
		},
		Events: map[string]ReputationEventRule{
			ReputationEventRegister:              {Enabled: true, Delta: 60},
			ReputationEventContentAudit:          {Enabled: true, Delta: 5},
			ReputationEventOwnAccountSecurity:    {Enabled: true, Delta: 20},
			ReputationEventUpstreamSecurity:      {Enabled: true, Delta: 5},
			ReputationEventUpstreamSafetyRefusal: {Enabled: true, Delta: 5},
			ReputationEventRecharge:              {Enabled: true, ThresholdAmount: 100, PointsPerThreshold: 5},
			ReputationEventRedeemBalance:         {Enabled: true, ThresholdAmount: 100, PointsPerThreshold: 5},
		},
	}
}

func ClampReputationScore(score int) int {
	if score < ReputationMinScore {
		return ReputationMinScore
	}
	if score > ReputationMaxScore {
		return ReputationMaxScore
	}
	return score
}

func ReputationThresholdPoints(amount, threshold float64, pointsPer int) int {
	if threshold <= 0 || pointsPer <= 0 || amount <= 0 {
		return 0
	}
	return int(amount/threshold+1e-9) * pointsPer
}

func CloneReputationSettings(in ReputationSettings) ReputationSettings {
	out := ReputationSettings{
		Enabled:      in.Enabled,
		InitialScore: in.InitialScore,
	}
	if len(in.Tiers) > 0 {
		out.Tiers = make([]ReputationTier, len(in.Tiers))
		copy(out.Tiers, in.Tiers)
	}
	if len(in.Events) > 0 {
		out.Events = make(map[string]ReputationEventRule, len(in.Events))
		for k, v := range in.Events {
			out.Events[k] = v
		}
	}
	return out
}

func OwnAccountReputationType(accountType string) bool {
	switch strings.TrimSpace(accountType) {
	case AccountTypeOAuth, AccountTypeSetupToken:
		return true
	default:
		return false
	}
}

func DefaultAccountReputationScoreEnabled(accountType string) bool {
	return OwnAccountReputationType(accountType)
}

func AccountReputationScoreEnabled(accountType string, override *bool) bool {
	if override != nil {
		return *override
	}
	return DefaultAccountReputationScoreEnabled(accountType)
}

func ResolveReputationSecurityEvent(accountType string) string {
	if OwnAccountReputationType(accountType) {
		return ReputationEventOwnAccountSecurity
	}
	return ReputationEventUpstreamSecurity
}

func IsReputationSecurityEvent(event string) bool {
	return event == ReputationEventOwnAccountSecurity ||
		event == ReputationEventUpstreamSecurity ||
		event == ReputationEventUpstreamSafetyRefusal
}

// AccountReputationTierID extracts the bound tier ID from account.Extra.
func AccountReputationTierID(account *Account) string {
	if account == nil || len(account.Extra) == 0 {
		return ""
	}
	raw, ok := account.Extra[AccountExtraReputationTierID]
	if !ok || raw == nil {
		return ""
	}
	if s, ok := raw.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

// AccountReputationScoreEnabledOverride extracts the explicit boolean override from account.Extra.
// Nil means follow the account-type default.
func AccountReputationScoreEnabledOverride(account *Account) *bool {
	if account == nil || len(account.Extra) == 0 {
		return nil
	}
	raw, ok := account.Extra[AccountExtraReputationScoreEnabled]
	if !ok || raw == nil {
		return nil
	}
	if v, ok := raw.(bool); ok {
		out := v
		return &out
	}
	return nil
}

// FloorReputationTier returns the highest-score tier whose score line is <= userScore.
// If userScore is below every tier line, the lowest-score tier is returned.
func FloorReputationTier(tiers []ReputationTier, userScore int) *ReputationTier {
	if len(tiers) == 0 {
		return nil
	}
	score := ClampReputationScore(userScore)
	var best *ReputationTier
	var lowest *ReputationTier
	for i := range tiers {
		tier := tiers[i]
		if lowest == nil || tier.Score < lowest.Score {
			copyTier := tier
			lowest = &copyTier
		}
		if tier.Score <= score && (best == nil || tier.Score > best.Score) {
			copyTier := tier
			best = &copyTier
		}
	}
	if best != nil {
		return best
	}
	return lowest
}

func ReputationTierByID(tiers []ReputationTier, tierID string) *ReputationTier {
	id := strings.TrimSpace(tierID)
	if id == "" {
		return nil
	}
	for i := range tiers {
		if tiers[i].ID == id {
			copyTier := tiers[i]
			return &copyTier
		}
	}
	return nil
}

func AccountMatchesReputationTier(account *Account, tierID string) bool {
	id := strings.TrimSpace(tierID)
	if id == "" || account == nil {
		return false
	}
	return AccountReputationTierID(account) == id
}

func FilterAccountsByReputationTier(accounts []Account, tierID string) []Account {
	id := strings.TrimSpace(tierID)
	if id == "" || len(accounts) == 0 {
		return nil
	}
	filtered := make([]Account, 0, len(accounts))
	for i := range accounts {
		if AccountReputationTierID(&accounts[i]) == id {
			filtered = append(filtered, accounts[i])
		}
	}
	return filtered
}

func newReputationTierID() (string, error) {
	var buf [6]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return "tier-" + hex.EncodeToString(buf[:]), nil
}

func NormalizeReputationSettings(in ReputationSettings) (ReputationSettings, error) {
	if in.InitialScore < ReputationMinScore || in.InitialScore > ReputationMaxScore {
		return ReputationSettings{}, infraerrors.BadRequest("INVALID_REPUTATION_INITIAL_SCORE", "初始分数必须在 0-100")
	}
	out := ReputationSettings{
		Enabled:      in.Enabled,
		InitialScore: in.InitialScore,
	}

	seenIDs := make(map[string]struct{}, len(in.Tiers))
	seenNames := make(map[string]struct{}, len(in.Tiers))
	seenScores := make(map[int]struct{}, len(in.Tiers))
	tiers := make([]ReputationTier, 0, len(in.Tiers))
	for _, tier := range in.Tiers {
		name := strings.TrimSpace(tier.Name)
		if name == "" {
			return ReputationSettings{}, infraerrors.BadRequest("INVALID_REPUTATION_TIER", "档位名称不能为空")
		}
		if tier.Score < ReputationMinScore || tier.Score > ReputationMaxScore {
			return ReputationSettings{}, infraerrors.BadRequest("INVALID_REPUTATION_TIER_SCORE", "档位分数必须在 0-100")
		}
		id := strings.TrimSpace(tier.ID)
		if id == "" {
			generated, err := newReputationTierID()
			if err != nil {
				return ReputationSettings{}, fmt.Errorf("generate reputation tier id: %w", err)
			}
			id = generated
		}
		if _, ok := seenIDs[id]; ok {
			return ReputationSettings{}, infraerrors.BadRequest("DUPLICATE_REPUTATION_TIER_ID", "档位 ID 不能重复")
		}
		nameKey := strings.ToLower(name)
		if _, ok := seenNames[nameKey]; ok {
			return ReputationSettings{}, infraerrors.BadRequest("DUPLICATE_REPUTATION_TIER_NAME", "档位名称不能重复")
		}
		if _, ok := seenScores[tier.Score]; ok {
			return ReputationSettings{}, infraerrors.BadRequest("DUPLICATE_REPUTATION_TIER_SCORE", "档位分数不能重复")
		}
		seenIDs[id] = struct{}{}
		seenNames[nameKey] = struct{}{}
		seenScores[tier.Score] = struct{}{}
		tiers = append(tiers, ReputationTier{ID: id, Name: name, Score: tier.Score})
	}
	if out.Enabled && len(tiers) == 0 {
		return ReputationSettings{}, infraerrors.BadRequest("REPUTATION_TIERS_REQUIRED", "开启信誉分调度时至少需要一个档位")
	}
	sort.SliceStable(tiers, func(i, j int) bool { return tiers[i].Score > tiers[j].Score })
	out.Tiers = tiers

	events := DefaultReputationSettings().Events
	for _, key := range reputationBuiltinEvents {
		rule := events[key]
		if incoming, ok := in.Events[key]; ok {
			rule.Enabled = incoming.Enabled
			switch key {
			case ReputationEventRegister:
				rule.Delta = out.InitialScore
			case ReputationEventRecharge, ReputationEventRedeemBalance:
				rule.ThresholdAmount = incoming.ThresholdAmount
				rule.PointsPerThreshold = incoming.PointsPerThreshold
				if rule.Enabled {
					if rule.ThresholdAmount <= 0 {
						return ReputationSettings{}, infraerrors.BadRequest("INVALID_REPUTATION_THRESHOLD", "满足额度必须大于 0")
					}
					if rule.PointsPerThreshold < 0 {
						return ReputationSettings{}, infraerrors.BadRequest("INVALID_REPUTATION_POINTS", "加分不能为负数")
					}
				}
			default:
				if incoming.Delta < 0 {
					return ReputationSettings{}, infraerrors.BadRequest("INVALID_REPUTATION_DELTA", "扣分请填正整数")
				}
				rule.Delta = incoming.Delta
			}
		}
		if key == ReputationEventRegister {
			rule.Delta = out.InitialScore
		}
		events[key] = rule
	}
	out.Events = events
	return out, nil
}

func ParseReputationSettings(raw string) ReputationSettings {
	if strings.TrimSpace(raw) == "" {
		return DefaultReputationSettings()
	}
	var parsed ReputationSettings
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return DefaultReputationSettings()
	}
	normalized, err := NormalizeReputationSettings(parsed)
	if err != nil {
		return DefaultReputationSettings()
	}
	return normalized
}

func MarshalReputationSettings(settings ReputationSettings) (string, error) {
	normalized, err := NormalizeReputationSettings(settings)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
