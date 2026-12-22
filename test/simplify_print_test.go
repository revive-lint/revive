package test_test

import (
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestSimplifyPrint(t *testing.T) {
	testRule(t, "simplify_print", &rule.SimplifyPrintRule{})
}

func TestSimplifyPrintImport(t *testing.T) {
	testRule(t, "simplify_print_import", &rule.SimplifyPrintRule{})
}

func TestSimplifyPrintConcat(t *testing.T) {
	testRule(t, "simplify_print_concat", &rule.SimplifyPrintRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"concat": true}},
	})
}

func TestSimplifyPrintConfigureResetsPreviousOptions(t *testing.T) {
	r := &rule.SimplifyPrintRule{}
	testRule(t, "simplify_print_concat", r, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"concat": true}},
	})
	testRule(t, "simplify_print", r)
}
