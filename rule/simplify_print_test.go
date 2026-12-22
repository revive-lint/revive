package rule_test

import (
	"errors"
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestSimplifyPrintRule_Configure(t *testing.T) {
	tests := []struct {
		name      string
		arguments lint.Arguments
		wantErr   error
	}{
		{
			name: "no arguments",
		},
		{
			name:      "concat enabled",
			arguments: lint.Arguments{map[string]any{"concat": true}},
		},
		{
			name:      "not a map",
			arguments: lint.Arguments{"concat"},
			wantErr:   errors.New("invalid argument to the simplify-print rule. Expecting a k,v map, got string"),
		},
		{
			name:      "unknown option",
			arguments: lint.Arguments{map[string]any{"unknown": true}},
			wantErr:   errors.New(`invalid argument to the simplify-print rule: unknown option "unknown"`),
		},
		{
			name:      "concat is not a bool",
			arguments: lint.Arguments{map[string]any{"concat": "yes"}},
			wantErr:   errors.New(`invalid argument to the simplify-print rule, bool expected for "concat". Got 'yes' (string)`),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r rule.SimplifyPrintRule

			err := r.Configure(tt.arguments)

			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantErr)
			}
			if err.Error() != tt.wantErr.Error() {
				t.Errorf("got error %q, want %q", err, tt.wantErr)
			}
		})
	}
}
