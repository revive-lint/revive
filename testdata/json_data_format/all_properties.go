package fixtures

func foo(xs []int) {
	for i, _ := range xs { // json:{"MATCH": "should omit 2nd value from range; this loop is equivalent to `for i := range ...`", "RuleName": "range", "Category": "style", "Confidence": 1, "ReplacementLine": "\tfor i := range xs {", "Position": {"Start": {"Line": 4, "Column": 9}, "End": {"Line": 4, "Column": 10}}}
		_ = i
	}
	for i, _ := range xs { // json:{"RuleName": "range", "Category": "style", "Confidence": 1}
		_ = i
	}
	for i, _ := range xs {
		_ = i // json:{"Failure": "should omit 2nd value from range; this loop is equivalent to `for i := range ...`", "Position": {"Start": {"Line": 10, "Column": 9}}}
	}
}
