package test_test

import (
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

func TestUnexportedReturn(t *testing.T) {
	testRule(t, "unexported_return_package_foo", &rule.UnexportedReturnRule{})
	testRule(t, "unexported_return_package_foo_test", &rule.UnexportedReturnRule{})
	testRule(t, "unexported_return_package_footest_test", &rule.UnexportedReturnRule{})
	testRule(t, "unexported_return_package_main", &rule.UnexportedReturnRule{})
	testRule(t, "unexported_return_package_main_test", &rule.UnexportedReturnRule{})
	testRule(t, "unexported_return_package_maintest_test", &rule.UnexportedReturnRule{})
}

func TestUnexportedReturn_withExternalTestPackage(t *testing.T) {
	files := map[string]string{
		"pub.go":               "package pub\n\ntype impl[T any] struct{ val T }\n\nfunc New[T any](v T) *impl[T] { return &impl[T]{val: v} }\n",
		"pub_internal_test.go": "package pub\n\nimport \"testing\"\n\nfunc TestInternal(_ *testing.T) { _ = New[int](1) }\n",
		"pub_external_test.go": "package pub_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/pub\"\n)\n\nfunc TestExternal(_ *testing.T) { _ = pub.New[string](\"x\") }\n",
	}
	filenames := []string{"pub.go", "pub_internal_test.go", "pub_external_test.go"}
	want := "exported func New returns unexported type *pub.impl[T], which can be annoying to use"
	cfg := lint.Config{
		Rules: lint.RulesConfig{
			"unexported-return": {},
		},
	}

	for run := range 20 {
		l := lint.New(func(path string) ([]byte, error) {
			return []byte(files[path]), nil
		}, 0)

		failures, err := l.Lint([][]string{filenames}, []lint.Rule{&rule.UnexportedReturnRule{}}, cfg)
		if err != nil {
			t.Fatalf("run %d: unexpected lint error: %v", run, err)
		}

		var got []lint.Failure
		for f := range failures {
			got = append(got, f)
		}
		if len(got) != 1 {
			t.Fatalf("run %d: got %d failures (%+v), want 1", run, len(got), got)
		}
		if got[0].Failure != want {
			t.Fatalf("run %d: got %q, want %q", run, got[0].Failure, want)
		}
	}
}
