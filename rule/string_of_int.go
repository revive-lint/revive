package rule

import (
	"go/ast"
	"go/types"

	"github.com/mgechev/revive/lint"
)

// StringOfIntRule warns when an integer is converted to a string using a string cast.
type StringOfIntRule struct{}

// Apply applies the rule to given file.
func (*StringOfIntRule) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	var failures []lint.Failure

	onFailure := func(failure lint.Failure) {
		failures = append(failures, failure)
	}

	astFile := file.AST
	file.Pkg.TypeCheck() //nolint:errcheck,gosec // G104: Errors unhandled

	w := &lintStringInt{file, onFailure}
	ast.Walk(w, astFile)

	return failures
}

// Name returns the rule name.
func (*StringOfIntRule) Name() string {
	return "string-of-int"
}

type lintStringInt struct {
	file      *lint.File
	onFailure func(lint.Failure)
}

func (w *lintStringInt) Visit(node ast.Node) ast.Visitor {
	ce, ok := node.(*ast.CallExpr)
	if !ok {
		return w
	}

	if !w.isCallStringCast(ce.Fun) {
		return w
	}

	if !w.isIntExpression(ce.Args) {
		return w
	}

	w.onFailure(lint.Failure{
		Category:   lint.FailureCategoryLogic,
		Confidence: 1,
		Node:       ce,
		Failure:    "dubious conversion of an integer into a string, use strconv.Itoa",
	})

	return w
}

func (w *lintStringInt) isCallStringCast(e ast.Expr) bool {
	t := w.file.Pkg.TypeOf(e)
	if t == nil {
		return false
	}

	tb, _ := t.Underlying().(*types.Basic)

	return tb != nil && tb.Kind() == types.String
}

func (w *lintStringInt) isIntExpression(es []ast.Expr) bool {
	if len(es) != 1 {
		return false
	}

	t := w.file.Pkg.TypeOf(es[0])
	if t == nil {
		return false
	}

	switch u := t.Underlying().(type) {
	case *types.Basic:
		return isIntBasic(u)
	case *types.Interface:
		// the underlying type of a type parameter is its constraint
		return isIntConstraint(u)
	}

	return false
}

// isIntBasic reports whether b is an integer type that yields a rune, rather
// than a string of digits, when converted to string.
func isIntBasic(b *types.Basic) bool {
	if b.Info()&types.IsInteger == 0 {
		return false
	}

	switch b.Kind() {
	case types.Byte, types.Rune, types.UntypedRune:
		return false
	}

	return true
}

// isIntConstraint reports whether the type set of a type parameter constraint
// holds only integer types that yield a rune when converted to string. A
// constraint that allows any other type is left alone, since the conversion may
// be the intended one for those types.
func isIntConstraint(iface *types.Interface) bool {
	if iface == nil || iface.NumMethods() != 0 {
		return false
	}

	terms := 0
	for i := range iface.NumEmbeddeds() {
		if union, ok := iface.EmbeddedType(i).(*types.Union); ok {
			for j := range union.Len() {
				if !isIntType(union.Term(j).Type()) {
					return false
				}

				terms++
			}

			continue
		}

		// a constraint that is a single type, such as [T int] or [T MyInt]
		if !isIntType(iface.EmbeddedType(i)) {
			return false
		}

		terms++
	}

	return terms > 0
}

// isIntType reports whether t is an integer type that yields a rune when
// converted to string.
func isIntType(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && isIntBasic(b)
}
