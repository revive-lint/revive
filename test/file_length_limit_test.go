package test_test

import (
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestFileLengthLimit(t *testing.T) {
	testRule(t, "file_length_limit_disabled", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{},
	})
	testRule(t, "file_length_limit_disabled", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(0)}},
	})
	testRule(t, "file_length_limit_disabled", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"skipComments": true, "skipBlankLines": true}},
	})
	testRule(t, "file_length_limit_9", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(9)}},
	})
	testRule(t, "file_length_limit_7_skip_comments", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(7), "skipComments": true}},
	})
	testRule(t, "file_length_limit_6_skip_blank", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(6), "skipBlankLines": true}},
	})
	testRule(t, "file_length_limit_4_skip_comments_skip_blank", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(4), "skipComments": true, "skipBlankLines": true}},
	})
	testRule(t, "file_length_limit_4_skip_comments_skip_blank", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(4), "skip-comments": true, "skip-blank-lines": true}},
	})
	testRule(t, "file_length_limit_4_skip_comments_skip_blank_overlap", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(4), "skipComments": true, "skipBlankLines": true}},
	})
}

func TestFileLengthLimitConfigureResetsPreviousOptions(t *testing.T) {
	r := &rule.FileLengthLimitRule{}
	testRule(t, "file_length_limit_4_skip_comments_skip_blank", r, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(4), "skipComments": true, "skipBlankLines": true}},
	})
	testRule(t, "file_length_limit_disabled", r)
	testRule(t, "file_length_limit_4_skip_comments_skip_blank", r, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(4), "skipComments": true, "skipBlankLines": true}},
	})
	testRule(t, "file_length_limit_9", r, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(9)}},
	})
}

func TestFileLengthLimitLongLine(t *testing.T) {
	testRule(t, "file_length_limit_long_line", &rule.FileLengthLimitRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{map[string]any{"max": int64(4)}},
	})
}

func TestFileLengthLimitEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		args    map[string]any
		wantMsg string
	}{
		{
			name:    "CRLF multi-line block comment with blank line",
			src:     "package p\r\n\r\n/*\r\nline1\r\n\r\nline2\r\n*/\r\nfunc a() {}\r\nfunc b() {}\r\n",
			args:    map[string]any{"max": int64(2), "skipComments": true, "skipBlankLines": true},
			wantMsg: "file length is 3 lines, which exceeds the limit of 2",
		},
		{
			name:    "line directives do not distort physical counts",
			src:     "package p\n/*line foo.go:100000000*/\n//line bar.go:500\n\nfunc a() {}\nfunc b() {}\n",
			args:    map[string]any{"max": int64(2), "skipComments": true, "skipBlankLines": true},
			wantMsg: "file length is 3 lines, which exceeds the limit of 2",
		},
		{
			name:    "multiple comments on one line with skipComments only",
			src:     "package p\n/* a */ // b\nfunc a() {}\nfunc b() {}\n",
			args:    map[string]any{"max": int64(2), "skipComments": true},
			wantMsg: "file length is 3 lines, which exceeds the limit of 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &rule.FileLengthLimitRule{}
			cfg := lint.Config{
				Rules: lint.RulesConfig{
					r.Name(): {Arguments: lint.Arguments{tt.args}},
				},
			}
			if err := r.Configure(lint.Arguments{tt.args}); err != nil {
				t.Fatalf("unexpected configure error: %v", err)
			}

			l := lint.New(func(string) ([]byte, error) {
				return []byte(tt.src), nil
			}, 0)
			failures, err := l.Lint([][]string{{"test.go"}}, []lint.Rule{r}, cfg)
			if err != nil {
				t.Fatalf("unexpected lint error: %v", err)
			}

			var got []lint.Failure
			for f := range failures {
				got = append(got, f)
			}
			if len(got) != 1 {
				t.Fatalf("got %d failures (%+v), want 1", len(got), got)
			}
			if got[0].Failure != tt.wantMsg {
				t.Fatalf("got failure %q, want %q", got[0].Failure, tt.wantMsg)
			}
		})
	}
}
