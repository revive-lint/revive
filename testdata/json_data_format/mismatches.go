package fixtures

func foo(xs []int) {
	for i, _ := range xs { // json:{"MATCH": "should omit 2nd value from range; this loop is equivalent to `for i := range ...`", "RuleName": "atomic", "Category": "logic", "Confidence": 0, "ReplacementLine": "\tfor i := range ys {", "Position": {"Start": {"Line": 4, "Column": 99}, "End": {"Line": 4, "Column": 99}}}
		_ = i
	}
	for i, _ := range xs { // json:{"Confidence": 0.5}
		_ = i
	}
	_ = xs // json:{"RuleName": "range", "Confidence": 0.8}
	for i, _ := range xs { // json:{"MATCH": "", "Failure": "should omit 2nd value from range; this loop is equivalent to `for i := range ...`"}
		_ = i
	}
}
