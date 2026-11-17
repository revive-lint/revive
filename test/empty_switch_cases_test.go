package test_test

import (
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestEmptySwitchCases(t *testing.T) {
	testRule(t, "empty_switch_cases", &rule.EmptySwitchCasesRule{})
	for _, key := range []string{"check-tagless-switch", "checkTaglessSwitch", "checktaglessswitch"} {
		testRule(t, "empty_switch_cases_check_tagless", &rule.EmptySwitchCasesRule{}, &lint.RuleConfig{
			Arguments: lint.Arguments{map[string]any{key: true}},
		})
	}
}

func TestEmptySwitchCasesConfigureResetsPreviousOptions(t *testing.T) {
	r := &rule.EmptySwitchCasesRule{}
	testRule(t, "empty_switch_cases_check_tagless", r, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"checkTaglessSwitch": true}},
	})
	testRule(t, "empty_switch_cases", r)
}
