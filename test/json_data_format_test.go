package test_test

import (
	"fmt"
	"go/token"
	"slices"
	"strings"
	"testing"

	"github.com/mgechev/revive/lint"
	"github.com/mgechev/revive/rule"
)

type recordingTB struct {
	testing.TB

	errors []string
}

func (*recordingTB) Helper() {}

func (r *recordingTB) Error(args ...any) {
	r.errors = append(r.errors, fmt.Sprint(args...))
}

func TestJsonDataFormat(t *testing.T) {
	testRule(t, "json_data_format_atomic", &rule.AtomicRule{})
}

func TestJsonDataFormatVarNaming(t *testing.T) {
	testRule(t, "json_data_format_var_naming", &rule.VarNamingRule{}, &lint.RuleConfig{})
}

func TestJsonDataFormatAllProperties(t *testing.T) {
	testRule(t, "json_data_format/all_properties", &rule.RangeRule{})
}

func TestJsonDataFormatPropertyMismatches(t *testing.T) {
	rec := &recordingTB{TB: t}
	testRule(rec, "json_data_format/mismatches", &rule.RangeRule{})

	wantSuffixes := []string{
		":4: \n" + strings.Join([]string{
			`Category: got "style", want "logic"`,
			"Confidence: got 1.000000, want 0.000000",
			"Position.End.Column: got 10, want 99",
			"Position.Start.Column: got 9, want 99",
			`Replacement: got "\tfor i := range xs {", want "\tfor i := range ys {"`,
			`RuleName: got "range", want "atomic"`,
		}, "\n"),
		":7: \nConfidence: got 1.000000, want 0.500000",
		":10: \n" + `want: {"RuleName":"range","Confidence":0.8}`,
		":11: \ngot:  should omit 2nd value from range; this loop is equivalent to `for i := range ...`\nwant: ",
	}
	if len(rec.errors) != len(wantSuffixes) {
		t.Fatalf("got %d errors (%v), want %d", len(rec.errors), rec.errors, len(wantSuffixes))
	}
	for i, want := range wantSuffixes {
		if !strings.HasSuffix(rec.errors[i], want) {
			t.Errorf("error[%d] = %q, want suffix %q", i, rec.errors[i], want)
		}
	}
}

func TestExtractInstructionFromJSONErrors(t *testing.T) {
	tests := []struct {
		input   string
		wantErr string
	}{
		{`{not-json}`, "invalid character"},
		{`{"MATCH": "x", "Line": 1}`, `unknown field "Line"`},
		{`{"Position": {"Start": {"Col": 9}}}`, `unknown field "Col"`},
		{`{"MATCH": "x"} {}`, "unexpected trailing data"},
		{`{"MATCH": "x"} trailing`, "invalid character"},
		{`{}`, "at least one property"},
		{`null`, "at least one property"},
		{`{"Position": {"Start": {}}}`, "at least one property"},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			_, err := extractInstructionFromJSON(tc.input, 1)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("extractInstructionFromJSON(%q) error = %v, want %q", tc.input, err, tc.wantErr)
			}
		})
	}
}

func TestCheckInstructionProperties(t *testing.T) {
	actual := lint.Failure{
		Failure: "bad", RuleName: "range", Category: lint.FailureCategoryStyle,
		Confidence: 0.8, ReplacementLine: "\tfor i := range xs { // json:{}",
		Position: lint.FailurePosition{
			Start: token.Position{Filename: "foo.go", Offset: 42, Line: 4, Column: 9},
			End:   token.Position{Filename: "foo.go", Offset: 43, Line: 4, Column: 10},
		},
	}
	tests := []struct {
		name     string
		jsonLine string
		failure  lint.Failure
		want     []string
	}{
		{
			"all properties including filename and offset",
			`{"MATCH":"bad","RuleName":"range","Category":"style","Confidence":0.8,"ReplacementLine":"\tfor i := range xs {",` +
				`"Position":{"Start":{"Filename":"foo.go","Offset":42,"Line":4,"Column":9},"End":{"Filename":"foo.go","Offset":43,"Line":4,"Column":10}}}`,
			actual,
			nil,
		},
		{"explicit zero values match", `{"MATCH":"bad","Confidence":0,"ReplacementLine":""}`, lint.Failure{Failure: "bad"}, nil},
		{"explicit empty replacement mismatches", `{"MATCH":"bad","ReplacementLine":""}`, actual, []string{`Replacement: got "\tfor i := range xs {", want ""`}},
		{"conflicting MATCH and Failure", `{"MATCH":"bad","Failure":"other"}`, actual, []string{`Failure: got "bad", want "other"`}},
		{
			"zero offset and empty filename mismatch",
			`{"MATCH":"bad","Position":{"Start":{"Filename":"","Offset":0},"End":{"Filename":"bar.go","Offset":0,"Line":5}}}`,
			actual,
			[]string{
				`Position.Start.Filename: got "foo.go", want ""`,
				"Position.Start.Offset: got 42, want 0",
				`Position.End.Filename: got "foo.go", want "bar.go"`,
				"Position.End.Offset: got 43, want 0",
				"Position.End.Line: got 4, want 5",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ins, err := extractInstructionFromJSON(tc.jsonLine, 4)
			if err != nil {
				t.Fatalf("extractInstructionFromJSON(%s): %v", tc.jsonLine, err)
			}
			if got := checkInstructionProperties(ins, tc.failure); !slices.Equal(got, tc.want) {
				t.Errorf("checkInstructionProperties(%s) = %v, want %v", tc.jsonLine, got, tc.want)
			}
		})
	}
}
