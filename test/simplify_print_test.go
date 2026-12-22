package test_test

import (
	"testing"

	"github.com/mgechev/revive/rule"
)

func TestSimplifyPrint(t *testing.T) {
	testRule(t, "simplify_print", &rule.SimplifyPrintRule{})
}

func TestSimplifyPrintImport(t *testing.T) {
	testRule(t, "simplify_print_import", &rule.SimplifyPrintRule{})
}
