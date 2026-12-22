package repository

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestFilterSchedulerExtraPreservesReputationKeys(t *testing.T) {
	extra := map[string]any{
		service.AccountExtraReputationTierID:       "tier-watch",
		service.AccountExtraReputationScoreEnabled: true,
		"unrelated_key":                            "dropped",
	}
	filtered := filterSchedulerExtra(extra)
	if filtered[service.AccountExtraReputationTierID] != "tier-watch" {
		t.Fatalf("expected reputation_tier_id preserved, got %#v", filtered)
	}
	if filtered[service.AccountExtraReputationScoreEnabled] != true {
		t.Fatalf("expected reputation_score_enabled preserved, got %#v", filtered)
	}
	if _, exists := filtered["unrelated_key"]; exists {
		t.Fatalf("expected unrelated key filtered out")
	}
}
