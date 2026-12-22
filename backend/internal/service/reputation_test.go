package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
)

type fakeReputationSettingRepo struct {
	mu     sync.Mutex
	values map[string]string
	getErr error
}

func newFakeReputationSettingRepo() *fakeReputationSettingRepo {
	return &fakeReputationSettingRepo{values: map[string]string{}}
}

func (r *fakeReputationSettingRepo) Get(ctx context.Context, key string) (*Setting, error) {
	v, err := r.GetValue(ctx, key)
	if err != nil {
		return nil, err
	}
	return &Setting{Key: key, Value: v}, nil
}

func (r *fakeReputationSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.getErr != nil {
		return "", r.getErr
	}
	v, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (r *fakeReputationSettingRepo) Set(ctx context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}

func (r *fakeReputationSettingRepo) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *fakeReputationSettingRepo) SetMultiple(ctx context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}

func (r *fakeReputationSettingRepo) GetAll(ctx context.Context) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

func (r *fakeReputationSettingRepo) Delete(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.values, key)
	return nil
}

type fakeReputationStore struct {
	mu           sync.Mutex
	scores       map[int64]int
	logs         []ReputationScoreLog
	tierCounts   map[string]int64
	getScoreHits int
}

func newFakeReputationStore() *fakeReputationStore {
	return &fakeReputationStore{
		scores:     map[int64]int{},
		tierCounts: map[string]int64{},
	}
}

func (s *fakeReputationStore) GetUserScore(ctx context.Context, userID int64, fallbackScore int) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.getScoreHits++
	if v, ok := s.scores[userID]; ok {
		return v, nil
	}
	return fallbackScore, nil
}

func (s *fakeReputationStore) GetUserScores(ctx context.Context, userIDs []int64, fallbackScore int) (map[int64]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[int64]int, len(userIDs))
	for _, id := range userIDs {
		if v, ok := s.scores[id]; ok {
			out[id] = v
		} else {
			out[id] = fallbackScore
		}
	}
	return out, nil
}

func (s *fakeReputationStore) ApplyScoreEvent(ctx context.Context, req ReputationStoreApplyRequest) (int, int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if req.Idempotent && req.RequestID != "" {
		for _, l := range s.logs {
			if l.UserID == req.UserID && l.Event == req.Event && l.RequestID == req.RequestID {
				cur := s.scores[req.UserID]
				return cur, cur, false, nil
			}
		}
	}
	before, ok := s.scores[req.UserID]
	if !ok {
		before = ClampReputationScore(req.FallbackScore)
	}
	var after int
	if req.Absolute != nil {
		after = ClampReputationScore(*req.Absolute)
	} else {
		after = ClampReputationScore(before + req.Delta)
	}
	actualDelta := after - before
	if actualDelta == 0 && !req.RecordZeroDelta {
		return before, after, false, nil
	}
	s.scores[req.UserID] = after
	s.logs = append(s.logs, ReputationScoreLog{
		ID:           int64(len(s.logs) + 1),
		UserID:       req.UserID,
		Event:        req.Event,
		Delta:        actualDelta,
		ScoreBefore:  before,
		ScoreAfter:   after,
		RequestID:    req.RequestID,
		AccountID:    req.AccountID,
		Amount:       req.Amount,
		ActorAdminID: req.ActorAdminID,
		Reason:       req.Reason,
	})
	return before, after, true, nil
}

func (s *fakeReputationStore) ListLogs(ctx context.Context, filter ReputationScoreLogFilter) (*ReputationScoreLogListResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]ReputationScoreLog, 0, len(s.logs))
	for _, l := range s.logs {
		if filter.UserID != nil && l.UserID != *filter.UserID {
			continue
		}
		if filter.Event != "" && l.Event != filter.Event {
			continue
		}
		out = append(out, l)
	}
	return &ReputationScoreLogListResult{Items: out, Total: int64(len(out)), Page: 1, Pages: 1}, nil
}

func (s *fakeReputationStore) CountAccountsByTierID(ctx context.Context, tierID string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tierCounts[tierID], nil
}

func (s *fakeReputationStore) GetAccountStats(ctx context.Context) (*ReputationAccountStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make(map[string]int64, len(s.tierCounts))
	var total int64
	for k, v := range s.tierCounts {
		cp[k] = v
		total += v
	}
	return &ReputationAccountStats{TotalAccounts: total, TierCounts: cp}, nil
}

func TestFloorReputationTier(t *testing.T) {
	tiers := DefaultReputationSettings().Tiers
	cases := []struct {
		score int
		want  string
	}{
		{100, "tier-premium"},
		{80, "tier-pass"},
		{60, "tier-pass"},
		{58, "tier-watch"},
		{50, "tier-watch"},
		{41, "tier-risk"},
		{40, "tier-risk"},
		{0, "tier-risk"},
	}
	for _, tc := range cases {
		got := FloorReputationTier(tiers, tc.score)
		if got == nil || got.ID != tc.want {
			t.Fatalf("score=%d got=%v want=%s", tc.score, got, tc.want)
		}
	}
}

func TestReputationThresholdPointsFloatingPrecision(t *testing.T) {
	if got := ReputationThresholdPoints(0.3, 0.1, 5); got != 15 {
		t.Fatalf("0.3/0.1*5 got=%d want 15", got)
	}
	if got := ReputationThresholdPoints(250, 100, 5); got != 10 {
		t.Fatalf("250/100*5 got=%d want 10", got)
	}
}

func TestReputationSettingsRefreshFailClosedAndDeepCopy(t *testing.T) {
	ctx := context.Background()
	settingRepo := newFakeReputationSettingRepo()
	store := newFakeReputationStore()
	svc := NewReputationService(settingRepo, store)

	cfg := DefaultReputationSettings()
	cfg.Enabled = true
	if _, err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("enable: %v", err)
	}

	// Mutating returned settings copy must not corrupt internal cached settings.
	gotCopy := svc.GetSettings(ctx)
	gotCopy.Tiers[0].Name = "MUTATED"
	gotCopy.Events[ReputationEventContentAudit] = ReputationEventRule{Enabled: false, Delta: 99}
	fresh := svc.GetSettings(ctx)
	if fresh.Tiers[0].Name == "MUTATED" || !fresh.Events[ReputationEventContentAudit].Enabled {
		t.Fatalf("GetSettings must return deep copy, got %#v", fresh)
	}

	// Simulate transient DB error after cache invalidation -> must NOT flip Enabled to false.
	svc.Invalidate()
	settingRepo.getErr = errors.New("connection reset")
	afterErr := svc.GetSettings(ctx)
	if !afterErr.Enabled {
		t.Fatalf("transient DB error must keep Enabled=true (fail-closed), got false")
	}
}

func TestReputationSettingsValidationAndTierInUse(t *testing.T) {
	ctx := context.Background()
	settingRepo := newFakeReputationSettingRepo()
	store := newFakeReputationStore()
	svc := NewReputationService(settingRepo, store)

	cfg := DefaultReputationSettings()
	cfg.Enabled = true
	if _, err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("enable default settings: %v", err)
	}

	store.tierCounts["tier-risk"] = 2
	cfgWithoutRisk := DefaultReputationSettings()
	cfgWithoutRisk.Enabled = true
	cfgWithoutRisk.Tiers = cfgWithoutRisk.Tiers[:3]
	if _, err := svc.UpdateSettings(ctx, cfgWithoutRisk); err == nil {
		t.Fatalf("expected REPUTATION_TIER_IN_USE error when deleting in-use tier")
	}

	cfgEmpty := DefaultReputationSettings()
	cfgEmpty.Enabled = true
	cfgEmpty.Tiers = nil
	if _, err := svc.UpdateSettings(ctx, cfgEmpty); err == nil {
		t.Fatalf("expected error when enabling with no tiers")
	}
}

func TestReputationScoringEventsIdempotencyAndZeroActor(t *testing.T) {
	ctx := context.Background()
	settingRepo := newFakeReputationSettingRepo()
	store := newFakeReputationStore()
	svc := NewReputationService(settingRepo, store)

	// Admin adjustment with actorAdminID=0 (API key) records nil ActorAdminID.
	if _, err := svc.AdminSetScore(ctx, 1, 0, 75, "api key adjust"); err != nil {
		t.Fatalf("admin adjust while disabled: %v", err)
	}
	if store.scores[1] != 75 {
		t.Fatalf("score=%d want 75", store.scores[1])
	}
	if len(store.logs) != 1 || store.logs[0].ActorAdminID != nil {
		t.Fatalf("expected nil ActorAdminID for actorAdminID=0, got %#v", store.logs)
	}

	cfg := DefaultReputationSettings()
	cfg.Enabled = true
	if _, err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("enable: %v", err)
	}

	svc.ApplyContentAudit(ctx, 1, "req-1")
	if store.scores[1] != 70 {
		t.Fatalf("after content audit score=%d want 70", store.scores[1])
	}

	oauthAcc := &Account{ID: 10, Type: AccountTypeOAuth}
	svc.ApplyStrongSecurity(ctx, 1, "req-2", oauthAcc, "cyber_policy")
	if store.scores[1] != 50 {
		t.Fatalf("after oauth strong security score=%d want 50", store.scores[1])
	}

	apiKeyAcc := &Account{ID: 11, Type: AccountTypeAPIKey}
	svc.ApplySafetyRefusal(ctx, 1, "req-3", apiKeyAcc, "SAFETY")
	if store.scores[1] != 50 {
		t.Fatalf("apikey default off should not deduct, got %d", store.scores[1])
	}

	apiKeyEnabledAcc := &Account{
		ID:    12,
		Type:  AccountTypeAPIKey,
		Extra: map[string]any{AccountExtraReputationScoreEnabled: true},
	}
	svc.ApplySafetyRefusal(ctx, 1, "req-4", apiKeyEnabledAcc, "content_filter")
	if store.scores[1] != 45 {
		t.Fatalf("apikey explicit true should deduct 5, got %d", store.scores[1])
	}

	// Recharge by PayAmount=250 (2 * 5 = +10) -> 55; duplicate orderID must be idempotent.
	svc.ApplyRecharge(ctx, 1, 250, 777)
	svc.ApplyRecharge(ctx, 1, 250, 777)
	if store.scores[1] != 55 {
		t.Fatalf("after idempotent recharge score=%d want 55", store.scores[1])
	}

	// Replay protection even when user is already at 100 (delta==0):
	if _, err := svc.AdminSetScore(ctx, 1, 9, 100, "top"); err != nil {
		t.Fatalf("set 100: %v", err)
	}
	svc.ApplyRecharge(ctx, 1, 200, 888) // delta 0, still records idempotency marker
	svc.ApplyContentAudit(ctx, 1, "req-drop") // 95
	svc.ApplyRecharge(ctx, 1, 200, 888) // replay old order 888 must NOT credit again
	if store.scores[1] != 95 {
		t.Fatalf("replayed order after 100-cap must not credit, got %d want 95", store.scores[1])
	}

	svc.ApplyRedeemBalance(ctx, 1, 100, "CODE-100")
	if store.scores[1] != 100 {
		t.Fatalf("after redeem score=%d want 100", store.scores[1])
	}
}

func TestReputationFilterCachingAndStickyDowngrade(t *testing.T) {
	ctx := context.Background()
	settingRepo := newFakeReputationSettingRepo()
	store := newFakeReputationStore()
	store.scores[42] = 60 // tier-pass
	svc := NewReputationService(settingRepo, store)

	cfg := DefaultReputationSettings()
	cfg.Enabled = true
	if _, err := svc.UpdateSettings(ctx, cfg); err != nil {
		t.Fatalf("enable: %v", err)
	}

	passAcc := Account{ID: 1, Extra: map[string]any{AccountExtraReputationTierID: "tier-pass"}}
	watchAcc := Account{ID: 2, Extra: map[string]any{AccountExtraReputationTierID: "tier-watch"}}
	unboundAcc := Account{ID: 3}
	all := []Account{passAcc, watchAcc, unboundAcc}

	filtered, err := svc.FilterAccounts(ctx, 42, all)
	if err != nil || len(filtered) != 1 || filtered[0].ID != 1 {
		t.Fatalf("first filter got=%v err=%v", filtered, err)
	}
	if _, err := svc.FilterAccounts(ctx, 42, all); err != nil {
		t.Fatalf("second filter err=%v", err)
	}
	if store.getScoreHits != 1 {
		t.Fatalf("expected score cache hit (1 store read), got %d", store.getScoreHits)
	}

	if !svc.IsAccountAllowed(ctx, 42, &passAcc) {
		t.Fatalf("expected passAcc allowed for score 60")
	}

	if _, err := svc.AdminSetScore(ctx, 42, 1, 50, "downgrade"); err != nil {
		t.Fatalf("downgrade: %v", err)
	}
	if svc.IsAccountAllowed(ctx, 42, &passAcc) {
		t.Fatalf("expected old sticky passAcc disallowed after downgrade to 50")
	}
	filtered, err = svc.FilterAccounts(ctx, 42, all)
	if err != nil || len(filtered) != 1 || filtered[0].ID != 2 {
		t.Fatalf("after downgrade got=%v err=%v", filtered, err)
	}

	if _, err := svc.FilterAccounts(ctx, 42, []Account{passAcc, unboundAcc}); !errors.Is(err, ErrNoAvailableAccounts) {
		t.Fatalf("expected ErrNoAvailableAccounts, got %v", err)
	}
}

func TestGatewayOpenAIAndGeminiGetSchedulableAccountStickyDowngradeReturnsNil(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxkey.UserID, int64(42))
	settingRepo := newFakeReputationSettingRepo()
	store := newFakeReputationStore()
	store.scores[42] = 50 // tier-watch
	repSvc := NewReputationService(settingRepo, store)

	cfg := DefaultReputationSettings()
	cfg.Enabled = true
	_, _ = repSvc.UpdateSettings(ctx, cfg)

	passAcc := &Account{
		ID:          101,
		Platform:    PlatformAnthropic,
		Status:      StatusActive,
		Schedulable: true,
		Extra:       map[string]any{AccountExtraReputationTierID: "tier-pass"},
	}

	gw := &GatewayService{
		accountRepo:       &stubSingleAccountRepo{account: passAcc},
		reputationService: repSvc,
		cfg:               &config.Config{},
	}
	got, err := gw.getSchedulableAccount(ctx, passAcc.ID)
	if err != nil || got != nil {
		t.Fatalf("GatewayService sticky mismatch should return (nil, nil), got (%v, %v)", got, err)
	}

	oai := &OpenAIGatewayService{
		accountRepo:       &stubSingleAccountRepo{account: passAcc},
		reputationService: repSvc,
		cfg:               &config.Config{},
	}
	got, err = oai.getSchedulableAccount(ctx, passAcc.ID)
	if err != nil || got != nil {
		t.Fatalf("OpenAIGatewayService sticky mismatch should return (nil, nil), got (%v, %v)", got, err)
	}

	gemini := &GeminiMessagesCompatService{
		accountRepo:       &stubSingleAccountRepo{account: passAcc},
		reputationService: repSvc,
		cfg:               &config.Config{},
	}
	got, err = gemini.getSchedulableAccount(ctx, passAcc.ID)
	if err != nil || got != nil {
		t.Fatalf("GeminiMessagesCompatService sticky mismatch should return (nil, nil), got (%v, %v)", got, err)
	}
}

type stubSingleAccountRepo struct {
	AccountRepository
	account *Account
}

func (s *stubSingleAccountRepo) GetByID(ctx context.Context, id int64) (*Account, error) {
	if s.account != nil && s.account.ID == id {
		cp := *s.account
		return &cp, nil
	}
	return nil, ErrAccountNotFound
}

func TestNormalizeAccountExtraForReputation(t *testing.T) {
	ctx := context.Background()
	settingRepo := newFakeReputationSettingRepo()
	store := newFakeReputationStore()
	svc := NewReputationService(settingRepo, store)

	// Even when disabled, explicitly supplied invalid tier must be rejected.
	if _, err := svc.NormalizeAccountExtraForCreate(ctx, map[string]any{
		AccountExtraReputationTierID: "tier-nonexistent",
	}); err == nil {
		t.Fatalf("expected invalid tier rejected even when feature disabled")
	}

	cfg := DefaultReputationSettings()
	cfg.Enabled = true
	_, _ = svc.UpdateSettings(ctx, cfg)

	created, err := svc.NormalizeAccountExtraForCreate(ctx, nil)
	if err != nil {
		t.Fatalf("create normalize: %v", err)
	}
	if created[AccountExtraReputationTierID] != "tier-pass" {
		t.Fatalf("default tier=%v want tier-pass", created[AccountExtraReputationTierID])
	}

	existing := map[string]any{
		AccountExtraReputationTierID:       "tier-premium",
		AccountExtraReputationScoreEnabled: false,
	}
	updated, err := svc.NormalizeAccountExtraForUpdate(ctx, existing, map[string]any{"foo": "bar"})
	if err != nil {
		t.Fatalf("update normalize: %v", err)
	}
	if updated[AccountExtraReputationTierID] != "tier-premium" || updated[AccountExtraReputationScoreEnabled] != false {
		t.Fatalf("omitted keys should be preserved, got %#v", updated)
	}

	// Explicit nil resets reputation_score_enabled back to default (key deleted).
	reset, err := svc.NormalizeAccountExtraForUpdate(ctx, existing, map[string]any{
		AccountExtraReputationTierID:       "tier-premium",
		AccountExtraReputationScoreEnabled: nil,
	})
	if err != nil {
		t.Fatalf("reset normalize: %v", err)
	}
	if _, exists := reset[AccountExtraReputationScoreEnabled]; exists {
		t.Fatalf("explicit nil should clear reputation_score_enabled, got %#v", reset)
	}

	bulk, err := svc.NormalizeAccountExtraForBulkUpdate(ctx, map[string]any{
		AccountExtraReputationTierID:       "tier-watch",
		AccountExtraReputationScoreEnabled: nil,
	})
	if err != nil || bulk[AccountExtraReputationTierID] != "tier-watch" {
		t.Fatalf("bulk valid failed: %v %#v", err, bulk)
	}
	if _, err := svc.NormalizeAccountExtraForBulkUpdate(ctx, map[string]any{
		AccountExtraReputationTierID: "tier-missing",
	}); err == nil {
		t.Fatalf("expected error for unknown tier in bulk update")
	}
}

func TestIsGeminiSafetyBlockReason(t *testing.T) {
	if !isGeminiSafetyBlockReason(geminiSignalContentFilter, "SAFETY") {
		t.Fatalf("expected SAFETY to be scored")
	}
	if !isGeminiSafetyBlockReason(geminiSignalPromptBlocked, "PROHIBITED_CONTENT") {
		t.Fatalf("expected PROHIBITED_CONTENT to be scored")
	}
	if isGeminiSafetyBlockReason(geminiSignalContentFilter, "RECITATION") {
		t.Fatalf("RECITATION must not be scored as safety violation")
	}
	if isGeminiSafetyBlockReason(geminiSignalContentFilter, "INVALID_REQUEST") {
		t.Fatalf("INVALID_REQUEST must not be scored")
	}
	if isGeminiSafetyBlockReason(geminiSignalContentFilter, "CANCELLED") {
		t.Fatalf("CANCELLED must not be scored")
	}
}
