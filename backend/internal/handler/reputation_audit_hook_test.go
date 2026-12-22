package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReputationAuditAndUpstreamDedupe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	// HTTP content-audit stages deduplicate to once per request.
	if !markReputationContentAuditScored(c, "http") {
		t.Fatalf("first http audit should score")
	}
	if markReputationContentAuditScored(c, "http") {
		t.Fatalf("second http audit should be deduplicated")
	}

	// WS turns score independently per turn.
	c.Set(securityAuditWSTurnContextKey, 1)
	if !markReputationContentAuditScored(c, "first_turn") {
		t.Fatalf("ws turn 1 should score")
	}
	if markReputationContentAuditScored(c, "subsequent_turn") {
		t.Fatalf("duplicate score on same ws turn 1 should be skipped")
	}
	c.Set(securityAuditWSTurnContextKey, 2)
	if !markReputationContentAuditScored(c, "subsequent_turn") {
		t.Fatalf("ws turn 2 should score independently")
	}

	// Upstream security deduplicates within a turn and resets on clearCyberPolicyAttemptState(c, true).
	if !markReputationUpstreamSecurityScored(c) {
		t.Fatalf("first upstream security should score")
	}
	if markReputationUpstreamSecurityScored(c) {
		t.Fatalf("second upstream security in same turn should be deduplicated")
	}
	clearCyberPolicyAttemptState(c, false)
	if markReputationUpstreamSecurityScored(c) {
		t.Fatalf("attempt reset without resetRecorded must keep upstream security dedupe")
	}
	clearCyberPolicyAttemptState(c, true)
	if !markReputationUpstreamSecurityScored(c) {
		t.Fatalf("next ws turn after resetRecorded should score again")
	}
}
