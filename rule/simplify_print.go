package rule

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/mgechev/revive/lint"
)

// SimplifyPrintRule spots calls to printing functions of the [fmt] package that have a simpler equivalent.
type SimplifyPrintRule struct {
	// concat enables suggesting string concatenation instead of [fmt.Sprintf].
	concat bool
}

var _ lint.ConfigurableRule = (*SimplifyPrintRule)(nil)

// Configure validates the rule configuration, and configures the rule accordingly.
//
// Configuration implements the [lint.ConfigurableRule] interface.
func (r *SimplifyPrintRule) Configure(arguments lint.Arguments) error {
	r.concat = false

	if len(arguments) == 0 {
		return nil
	}

	args, ok := arguments[0].(map[string]any)
	if !ok {
		return fmt.Errorf("invalid argument to the simplify-print rule. Expecting a k,v map, got %T", arguments[0])
	}

	for k, v := range args {
		if !isRuleOption(k, "concat") {
			return fmt.Errorf("invalid argument to the simplify-print rule: unknown option %q", k)
		}

		concat, ok := v.(bool)
		if !ok {
			return fmt.Errorf("invalid argument to the simplify-print rule, bool expected for %q. Got '%v' (%T)", k, v, v)
		}
		r.concat = concat
	}

	return nil
}

// Apply applies the rule to given file.
func (r *SimplifyPrintRule) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	// On error the type information is partial, which is enough to check the calls whose types are known.
	file.Pkg.TypeCheck() //nolint:errcheck,gosec // G104: Errors unhandled

	var failures []lint.Failure
	w := newLintSimplifyPrint(file.Pkg, r.concat)
	ast.Inspect(file.AST, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		if failure := w.check(call); failure != nil {
			failure.Category = lint.FailureCategoryStyle
			failure.Node = call
			failures = append(failures, *failure)
		}

		return true
	})

	return failures
}

// Name returns the rule name.
func (*SimplifyPrintRule) Name() string {
	return "simplify-print"
}

// printFunc describes a printing function of the fmt package.
type printFunc struct {
	family    string // name of the function without the "f" suffix
	hasWriter bool   // the first argument is an io.Writer
	hasFormat bool   // the function takes a format string
}

var printFuncs = map[string]printFunc{
	"Print":   {family: "Print"},
	"Printf":  {family: "Print", hasFormat: true},
	"Fprint":  {family: "Fprint", hasWriter: true},
	"Fprintf": {family: "Fprint", hasWriter: true, hasFormat: true},
	"Sprint":  {family: "Sprint"},
	"Sprintf": {family: "Sprint", hasFormat: true},
}

type lintSimplifyPrint struct {
	info *types.Info
	// stringer and formatter are the interfaces of the fmt package, nil if its type information is not available.
	stringer, formatter *types.Interface
	concat              bool
}

func newLintSimplifyPrint(pkg *lint.Package, concat bool) lintSimplifyPrint {
	w := lintSimplifyPrint{info: pkg.TypesInfo(), concat: concat}
	for _, imported := range pkg.TypesPkg().Imports() {
		if imported.Path() == "fmt" {
			w.stringer = lookupInterface(imported, "Stringer")
			w.formatter = lookupInterface(imported, "Formatter")
		}
	}
	return w
}

// lookupInterface returns the interface declared in the package with the given name, or nil if there is none.
func lookupInterface(pkg *types.Package, name string) *types.Interface {
	obj := pkg.Scope().Lookup(name)
	if obj == nil {
		return nil
	}
	iface, _ := obj.Type().Underlying().(*types.Interface)
	return iface
}

// check returns a failure with its message and confidence, or nil if the call can't be simplified.
func (w lintSimplifyPrint) check(call *ast.CallExpr) *lint.Failure {
	name := w.fmtFuncName(call.Fun)
	fn, ok := printFuncs[name]
	if !ok || call.Ellipsis.IsValid() {
		return nil
	}

	args := call.Args
	writer := ""
	if fn.hasWriter {
		if len(args) == 0 {
			return nil
		}
		writer = "w"
		args = args[1:]
	}

	switch {
	case len(args) == 1:
		return w.checkSingleArg(name, fn, writer, args[0])
	case len(args) == 2 && fn.hasFormat:
		return w.checkFormat(name, fn, writer, args[0], args[1])
	default:
		return nil
	}
}

// checkSingleArg checks calls that print just a newline, and calls to [fmt.Sprint] and [fmt.Sprintf] with a string.
func (w lintSimplifyPrint) checkSingleArg(name string, fn printFunc, writer string, arg ast.Expr) *lint.Failure {
	if fn.family == "Sprint" && !fn.hasFormat {
		if !w.isString(arg) {
			return nil
		}
		return newPrintFailure(1, printCall(name, writer, "..."), "its argument, it is already a string")
	}

	text, ok := stringLiteral(arg)
	if !ok && fn.family == "Sprint" {
		return w.checkFormatOnly(name, writer, arg)
	}
	if text != "\n" {
		return nil
	}

	original := printCall(name, writer, `"\n"`)
	if fn.family == "Sprint" {
		return newPrintFailure(1, original, `"\n"`)
	}
	return newPrintFailure(1, original, printCall(fn.family+"ln", writer))
}

// checkFormatOnly checks calls to [fmt.Sprintf] with just a format that is not a literal.
// Literals are left to the rule unnecessary-format.
func (w lintSimplifyPrint) checkFormatOnly(name, writer string, format ast.Expr) *lint.Failure {
	if !w.isString(format) {
		return nil
	}

	confidence := 0.8 // the result differs if the string contains "%"
	if value := w.info.Types[format].Value; value != nil {
		if strings.Contains(constant.StringVal(value), "%") {
			return nil
		}
		confidence = 1
	}
	return newPrintFailure(confidence, printCall(name, writer, "..."), "its argument, it is already a string")
}

// checkFormat checks calls that format a single argument, with or without a newline after it.
func (w lintSimplifyPrint) checkFormat(name string, fn printFunc, writer string, formatArg, arg ast.Expr) *lint.Failure {
	format, ok := stringLiteral(formatArg)
	if !ok {
		return nil
	}

	verb, newline := strings.CutSuffix(format, "\n")
	confidence := 1.0
	switch verb {
	case "%v": // the verb used by the functions without format
	case "%s":
		confidence = w.stringVerbConfidence(arg)
		if confidence == 0 {
			return nil
		}
	default:
		if !w.concat || fn.family != "Sprint" || !w.isString(arg) {
			return nil
		}
		concatenation, ok := formatToConcatenation(format)
		if !ok {
			return nil
		}
		return newPrintFailure(1, printCall(name, writer, strconv.Quote(format), "..."), concatenation)
	}

	original := printCall(name, writer, strconv.Quote(format), "...")
	if fn.family == "Sprint" && !newline && w.isString(arg) {
		return newPrintFailure(confidence, original, "its argument, it is already a string")
	}

	if w.isRejectedByVet(arg, newline) {
		return nil
	}

	replacement := fn.family
	if newline {
		replacement += "ln"
	}
	return newPrintFailure(confidence, original, printCall(replacement, writer, "..."))
}

// formatToConcatenation returns the string concatenation equivalent to the format,
// or false if the format is not a text with a single %s or %v at its start or end.
func formatToConcatenation(format string) (string, bool) {
	for _, verb := range []string{"%s", "%v"} {
		if before, ok := strings.CutSuffix(format, verb); ok && !hasDirective(before) {
			return quoteFormatText(before) + " + ...", true
		}
		if after, ok := strings.CutPrefix(format, verb); ok && !hasDirective(after) {
			return "... + " + quoteFormatText(after), true
		}
	}
	return "", false
}

// hasDirective returns true if the format contains a "%" that is not escaped as "%%".
func hasDirective(format string) bool {
	return strings.Contains(strings.ReplaceAll(format, "%%", ""), "%")
}

// quoteFormatText returns the Go string literal of the text printed by a format without directives.
func quoteFormatText(format string) string {
	return strconv.Quote(strings.ReplaceAll(format, "%%", "%"))
}

// fmtFuncName returns the name of the selected function of the standard fmt package, or an empty string for others.
func (w lintSimplifyPrint) fmtFuncName(fun ast.Expr) string {
	sel, ok := ast.Unparen(fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	pkgName, ok := w.info.Uses[id].(*types.PkgName)
	if !ok || pkgName.Imported().Path() != "fmt" {
		return ""
	}
	return sel.Sel.Name
}

// isString returns true if the type of the expression is exactly string.
func (w lintSimplifyPrint) isString(expr ast.Expr) bool {
	typ := w.info.TypeOf(expr)
	return typ != nil && types.Identical(typ, types.Typ[types.String])
}

// stringVerbConfidence returns how certain it is that the verbs %s and %v format the expression the same way,
// 0 if they may not.
func (w lintSimplifyPrint) stringVerbConfidence(expr ast.Expr) float64 {
	typ := w.info.TypeOf(expr)
	if typ == nil || w.stringer == nil || w.formatter == nil {
		return 0
	}
	typ = types.Unalias(typ)

	if _, ok := typ.(*types.TypeParam); ok || isReflectValue(typ) || types.Implements(typ, w.formatter) {
		return 0
	}

	errorInterface, _ := errorType.Underlying().(*types.Interface)
	if types.Implements(typ, errorInterface) || types.Implements(typ, w.stringer) {
		// The verbs format a nil interface differently, and the dynamic type may implement fmt.Formatter.
		return 0.8
	}

	if basic, ok := typ.Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
		return 1
	}
	return 0
}

// isRejectedByVet returns true if go vet reports the constant when it is passed to a printing function without format.
func (w lintSimplifyPrint) isRejectedByVet(expr ast.Expr, newline bool) bool {
	value := w.info.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return false
	}
	text := constant.StringVal(value)
	return strings.Contains(text, "%") || (newline && strings.HasSuffix(text, "\n"))
}

// isReflectValue returns true for [reflect.Value], which is formatted as the value it holds.
func isReflectValue(typ types.Type) bool {
	named, ok := typ.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "reflect" && obj.Name() == "Value"
}

// stringLiteral returns the value of the expression if it is a string literal.
func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := ast.Unparen(expr).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	return value, err == nil
}

func newPrintFailure(confidence float64, original, replacement string) *lint.Failure {
	return &lint.Failure{
		Confidence: confidence,
		Failure:    fmt.Sprintf("replace %s by %s", original, replacement),
	}
}

// printCall returns the source of a call to a function of the fmt package, the writer is omitted if empty.
func printCall(name, writer string, args ...string) string {
	if writer != "" {
		args = append([]string{writer}, args...)
	}
	return "fmt." + name + "(" + strings.Join(args, ", ") + ")"
}
