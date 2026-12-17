package test_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestUnclosedHTTPBody(t *testing.T) {
	testRule(t, "unclosed_http_body", &rule.UnclosedHTTPBodyRule{})
}

func TestUnclosedHTTPBodyTypeError(t *testing.T) {
	testRule(t, "unclosed_http_body_type_error", &rule.UnclosedHTTPBodyRule{})
}

func TestUnclosedHTTPBodyFailuresInSourceOrder(t *testing.T) {
	path := filepath.Join("..", "testdata", "unclosed_http_body_order.go")
	l := lint.New(os.ReadFile, 0)

	failures, err := l.Lint([][]string{{path}}, []lint.Rule{&rule.UnclosedHTTPBodyRule{}}, lint.Config{})
	if err != nil {
		t.Fatalf("Linting %s: %v", path, err)
	}

	var lines []int
	for f := range failures {
		lines = append(lines, f.Position.Start.Line)
	}

	want := []int{6, 7, 8, 9, 10, 11, 12}
	if !slices.Equal(lines, want) {
		t.Errorf("got failures at lines %v, want %v", lines, want)
	}
}
