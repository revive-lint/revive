package fixtures

import "example.invalid/dep"

func unresolvedResult() dep.Result { return dep.Result{} }

func unresolvedTupleResult() (int, dep.Result) { return 0, dep.Result{} }

func unresolvedTypes() {
	unresolvedResult()
	unresolvedTupleResult()
}
