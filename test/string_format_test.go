package test_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestStringFormat(t *testing.T) {
	testRule(t, "string_format", &rule.StringFormatRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{
			[]any{
				"stringFormatMethod1", // The first argument is checked by default
				"/^[A-Z]/",
				"must start with a capital letter",
			},

			[]any{
				"stringFormatMethod2[2].d",
				`/[^\.]$/`,
			}, // Must not end with a period
			[]any{
				"s.Method3[2]",
				"!/^[Tt][Hh]/",
				"must not start with 'th'",
			},
			[]any{
				"s.Method4", // same as before, but called from a struct
				"!/^[Ot][Tt]/",
				"must not start with 'ot'",
			},
		},
	})
}

func TestStringFormatDuplicatedStrings(t *testing.T) {
	testRule(t, "string_format_issue_1063", &rule.StringFormatRule{}, &lint.RuleConfig{
		Arguments: lint.Arguments{[]any{
			"fmt.Errorf[0],errors.New[0]",
			"/^([^A-Z]|$)/",
			"must not start with a capital letter",
		}},
	})
}

func TestStringFormatConfigureResetsPreviousRules(t *testing.T) {
	r := &rule.StringFormatRule{}
	testRule(t, "string_format_config_reset", r, &lint.RuleConfig{
		Arguments: lint.Arguments{[]any{"fmt.Errorf[0]", "/^good$/", "old configuration was applied"}},
	})
	testRule(t, "string_format_config_reset_ok", r, &lint.RuleConfig{
		Arguments: lint.Arguments{[]any{"errors.New[0]", "/^good$/"}},
	})
}

// The shared testRule harness lints a single file, so the concurrent case generates its own files.
func TestStringFormatConcurrentFiles(t *testing.T) {
	const fileCount = 32
	dir := t.TempDir()
	files := make([]string, 0, fileCount)
	for i := range fileCount {
		filename := filepath.Join(dir, fmt.Sprintf("file%d.go", i))
		source := fmt.Sprintf("package fixtures\nimport \"fmt\"\nfunc f%d() { fmt.Errorf(\"bad\") }\n", i)
		if err := os.WriteFile(filename, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, filename)
	}

	r := &rule.StringFormatRule{}
	if err := r.Configure(lint.Arguments{[]any{"fmt.Errorf[0]", "/^good$/"}}); err != nil {
		t.Fatal(err)
	}
	linter := lint.New(os.ReadFile, 0)
	failures, err := linter.Lint([][]string{files}, []lint.Rule{r}, lint.Config{})
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]int{}
	for failure := range failures {
		got[failure.Position.Start.Filename]++
	}
	for _, filename := range files {
		if got[filename] != 1 {
			t.Errorf("%s: got %d findings, want 1", filename, got[filename])
		}
	}
}
