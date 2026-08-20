package domain

import (
	"testing"
	"time"
)

func TestDefaultRuleIsNotPrimaryMatch(t *testing.T) {
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	rule := &Rule{IsDefault: true, Status: RuleStatusActive, EffectiveFrom: now.Add(-time.Hour)}
	if rule.IsPrimaryMatch(&RightsCase{Category: "劳动报酬"}, now) {
		t.Fatal("default rule competed with specific matches")
	}
}
