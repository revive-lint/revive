package rule

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/mgechev/revive/lint"
)

// RedundantVarDeclRule warns on variable declarations made redundant by a later short variable declaration
// that redeclares the same variable in the same block.
type RedundantVarDeclRule struct {
	// onlyTypes restricts the rule to variables of these types. Empty means all types.
	onlyTypes map[string]struct{}
}

var _ lint.ConfigurableRule = (*RedundantVarDeclRule)(nil)

// Configure validates the rule configuration, and configures the rule accordingly.
//
// Configuration implements the [lint.ConfigurableRule] interface.
func (r *RedundantVarDeclRule) Configure(arguments lint.Arguments) error {
	r.onlyTypes = nil

	if len(arguments) == 0 {
		return nil
	}

	args, ok := arguments[0].(map[string]any)
	if !ok {
		return fmt.Errorf("invalid argument to the redundant-var-decl rule. Expecting a k,v map, got %T", arguments[0])
	}

	for k, v := range args {
		if !isRuleOption(k, "onlyTypes") {
			return fmt.Errorf("invalid argument to the redundant-var-decl rule: unknown option %q", k)
		}

		list, ok := v.([]any)
		if !ok {
			return fmt.Errorf("invalid argument to the redundant-var-decl rule, []string expected for %q. Got '%v' (%T)", k, v, v)
		}

		for _, item := range list {
			typeName, ok := item.(string)
			if !ok {
				return fmt.Errorf("invalid argument to the redundant-var-decl rule, string expected in %q. Got '%v' (%T)", k, item, item)
			}
			if r.onlyTypes == nil {
				r.onlyTypes = map[string]struct{}{}
			}
			r.onlyTypes[typeName] = struct{}{}
		}
	}

	return nil
}

// Apply applies the rule to given file.
func (r *RedundantVarDeclRule) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	var failures []lint.Failure

	file.Pkg.TypeCheck() //nolint:errcheck,gosec // G104: Errors unhandled
	info := file.Pkg.TypesInfo()
	if info == nil {
		return nil
	}

	w := lintRedundantVarDecl{
		file:      file,
		info:      info,
		onlyTypes: r.onlyTypes,
		onFailure: func(failure lint.Failure) {
			failures = append(failures, failure)
		},
	}

	ast.Inspect(file.AST, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncDecl:
			if n.Body != nil {
				w.checkFunc(n.Body)
			}
			return false
		case *ast.FuncLit:
			w.checkFunc(n.Body)
			return false
		}
		return true
	})

	return failures
}

// Name returns the rule name.
func (*RedundantVarDeclRule) Name() string {
	return "redundant-var-decl"
}

type lintRedundantVarDecl struct {
	file      *lint.File
	info      *types.Info
	onlyTypes map[string]struct{}
	onFailure func(lint.Failure)
}

// isSelectedType reports whether variables of type t are checked.
// A type is selected by its name qualified with the package name (e.g. "io.Reader")
// or with the full package path (e.g. "github.com/user/repo/pkg.Type").
func (w lintRedundantVarDecl) isSelectedType(t types.Type) bool {
	if len(w.onlyTypes) == 0 {
		return true
	}

	byName := types.TypeString(t, func(p *types.Package) string { return p.Name() })
	if _, ok := w.onlyTypes[byName]; ok {
		return true
	}

	_, ok := w.onlyTypes[types.TypeString(t, nil)]
	return ok
}

// checkFunc checks the statement lists of a function body.
// Nested function literals are checked on their own, because a goto cannot cross function boundaries.
func (w lintRedundantVarDecl) checkFunc(body *ast.BlockStmt) {
	// Moving a declaration down may make an existing goto jump over it, which does not compile.
	hasGoto := containsGoto(body)

	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			w.checkFunc(n.Body)
			return false
		case *ast.BlockStmt:
			if !hasGoto {
				w.checkStmts(n.List)
			}
		case *ast.CaseClause:
			if !hasGoto {
				w.checkStmts(n.Body)
			}
		case *ast.CommClause:
			if !hasGoto {
				w.checkStmts(n.Body)
			}
		}
		return true
	})
}

func (w lintRedundantVarDecl) checkStmts(stmts []ast.Stmt) {
	for i, stmt := range stmts {
		declStmt, ok := stmt.(*ast.DeclStmt)
		if !ok {
			continue
		}

		genDecl, ok := declStmt.Decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.VAR {
			continue
		}

		for j, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok || len(valueSpec.Values) > 0 {
				continue
			}

			for _, name := range valueSpec.Names {
				isOnlyName := len(genDecl.Specs) == 1 && len(valueSpec.Names) == 1
				w.checkName(name, isOnlyName, genDecl.Specs[j+1:], stmts[i+1:])
			}
		}
	}
}

// checkName reports name if the first statement referring to it is a short variable declaration
// that redeclares it with the very same type.
// isOnlyName tells whether the var declaration declares nothing but name.
func (w lintRedundantVarDecl) checkName(name *ast.Ident, isOnlyName bool, laterSpecs []ast.Spec, laterStmts []ast.Stmt) {
	if name.Name == "_" {
		return
	}

	obj, ok := w.info.Defs[name].(*types.Var)
	if !ok || !isResolvedType(obj.Type()) || !w.isSelectedType(obj.Type()) {
		return
	}

	for _, spec := range laterSpecs {
		if w.refersTo(spec, obj) {
			return
		}
	}

	for _, stmt := range laterStmts {
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok || assign.Tok != token.DEFINE {
			if w.refersTo(stmt, obj) {
				return
			}
			continue
		}

		idx := w.lhsIndex(assign, obj)
		if idx < 0 {
			if w.refersTo(stmt, obj) {
				return
			}
			continue
		}

		for _, rhs := range assign.Rhs {
			if w.refersTo(rhs, obj) {
				return
			}
		}

		inferred := w.inferredType(assign, idx)
		if !isResolvedType(inferred) || !types.Identical(obj.Type(), inferred) {
			return
		}

		fix := "remove the var declaration"
		if !isOnlyName {
			fix = fmt.Sprintf("remove %q from the var declaration", name.Name)
		}
		w.onFailure(lint.Failure{
			Confidence: 1,
			Node:       name,
			Category:   lint.FailureCategoryStyle,
			Failure: fmt.Sprintf(
				"redundant declaration of %q: it is redeclared by := on line %d; %s",
				name.Name, w.file.ToPosition(assign.Pos()).Line, fix,
			),
		})
		return
	}
}

// lhsIndex returns the index of the identifier on the left side of assign that redeclares obj, or -1.
func (w lintRedundantVarDecl) lhsIndex(assign *ast.AssignStmt, obj types.Object) int {
	for i, lhs := range assign.Lhs {
		id, ok := lhs.(*ast.Ident)
		if ok && w.info.Uses[id] == obj {
			return i
		}
	}
	return -1
}

func (w lintRedundantVarDecl) refersTo(node ast.Node, obj types.Object) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && w.info.Uses[id] == obj {
			found = true
		}
		return !found
	})
	return found
}

// inferredType returns the type the variable at index idx of the left side of assign
// would get if the short variable declaration declared it.
func (w lintRedundantVarDecl) inferredType(assign *ast.AssignStmt, idx int) types.Type {
	if len(assign.Lhs) == len(assign.Rhs) {
		return w.standaloneType(assign.Rhs[idx])
	}

	if len(assign.Rhs) != 1 {
		return nil
	}

	rhs := ast.Unparen(assign.Rhs[0])
	if _, ok := rhs.(*ast.CallExpr); ok {
		// The results of a multi-value call are typed; they are recorded as a tuple.
		tuple, ok := w.info.TypeOf(rhs).(*types.Tuple)
		if !ok || idx >= tuple.Len() {
			return nil
		}
		return tuple.At(idx).Type()
	}

	// Comma-ok expressions: map index, type assertion and channel receive.
	switch idx {
	case 0:
		return w.standaloneType(rhs)
	case 1:
		return types.Typ[types.Bool]
	default:
		return nil
	}
}

// standaloneType returns the type a variable initialized with expr would get in a short variable declaration,
// or nil if it is unknown or expr cannot be used without the type of the variable it is assigned to.
func (w lintRedundantVarDecl) standaloneType(expr ast.Expr) types.Type {
	t := w.contextFreeType(expr)
	if t == nil || t == types.Typ[types.UntypedNil] {
		return nil
	}
	return types.Default(t)
}

// contextFreeType returns the type of expr, possibly untyped, evaluated outside of its assignment context.
// The type recorded by the type checker is not enough: in an assignment, untyped values
// (constants, comparisons, nil) are recorded with the type of the variable they are assigned to.
// The expression is not type-checked again, because that may modify the package scope shared by all files.
func (w lintRedundantVarDecl) contextFreeType(expr ast.Expr) types.Type {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return untypedLiteralType(e.Kind)
	case *ast.Ident:
		return w.objectType(e)
	case *ast.SelectorExpr:
		if _, ok := w.info.Selections[e]; !ok {
			return w.objectType(e.Sel) // qualified identifier
		}
	case *ast.UnaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.XOR, token.NOT:
			return w.contextFreeType(e.X)
		}
	case *ast.BinaryExpr:
		return w.binaryExprType(e)
	case *ast.CallExpr:
		if w.isUntypedBuiltinCall(e) {
			return nil
		}
	case *ast.IndexExpr:
		if w.isGenericFunc(e.X) {
			return nil
		}
	case *ast.IndexListExpr:
		if w.isGenericFunc(e.X) {
			return nil
		}
	}

	t := w.info.TypeOf(expr)
	if tuple, ok := t.(*types.Tuple); ok {
		// Comma-ok expressions are recorded as a tuple of the value and a boolean.
		if tuple.Len() == 0 {
			return nil
		}
		return tuple.At(0).Type()
	}
	return t
}

// objectType returns the type of the object id refers to.
func (w lintRedundantVarDecl) objectType(id *ast.Ident) types.Type {
	obj := w.info.Uses[id]
	if obj == nil || w.isGenericFunc(id) {
		return nil
	}
	return obj.Type()
}

func (w lintRedundantVarDecl) binaryExprType(expr *ast.BinaryExpr) types.Type {
	switch expr.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return types.Typ[types.UntypedBool]
	case token.SHL, token.SHR:
		t := w.contextFreeType(expr.X)
		if isUntyped(t) && t != types.Typ[types.UntypedInt] {
			return nil // the result depends on whether the shift is constant
		}
		return t
	}

	x, y := w.contextFreeType(expr.X), w.contextFreeType(expr.Y)
	if x == nil || y == nil {
		return nil
	}
	xBasic, ok := x.(*types.Basic)
	if !ok || !isUntyped(x) {
		return x
	}
	yBasic, ok := y.(*types.Basic)
	if !ok || !isUntyped(y) {
		return y
	}

	// The result has the kind of the operand that appears later in the list: integer, rune, floating-point, complex.
	// The untyped kinds are declared in that order.
	if xBasic.Kind() > yBasic.Kind() {
		return x
	}
	return y
}

// isUntypedBuiltinCall reports whether call is a call to a built-in function
// that returns an untyped constant when all its arguments are untyped.
func (w lintRedundantVarDecl) isUntypedBuiltinCall(call *ast.CallExpr) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	if _, ok := w.info.Uses[id].(*types.Builtin); !ok {
		return false
	}

	switch id.Name {
	case "complex", "imag", "max", "min", "real":
		// may return an untyped constant
	default:
		return false
	}

	for _, arg := range call.Args {
		if t := w.contextFreeType(arg); t != nil && !isUntyped(t) {
			return false
		}
	}
	return true
}

// isGenericFunc reports whether expr names a generic function.
// Its type arguments may be inferred from the type of the variable it is assigned to.
func (w lintRedundantVarDecl) isGenericFunc(expr ast.Expr) bool {
	var id *ast.Ident
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return false
	}

	fn, ok := w.info.Uses[id].(*types.Func)
	if !ok {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	return ok && sig.TypeParams().Len() > 0
}

func isUntyped(t types.Type) bool {
	basic, ok := t.(*types.Basic)
	return ok && basic.Info()&types.IsUntyped != 0
}

func untypedLiteralType(kind token.Token) types.Type {
	switch kind {
	case token.INT:
		return types.Typ[types.UntypedInt]
	case token.FLOAT:
		return types.Typ[types.UntypedFloat]
	case token.IMAG:
		return types.Typ[types.UntypedComplex]
	case token.CHAR:
		return types.Typ[types.UntypedRune]
	case token.STRING:
		return types.Typ[types.UntypedString]
	default:
		return nil
	}
}

// isResolvedType reports whether t is known and does not contain types the type checker failed to resolve.
// Two types with unresolved parts may be reported as identical even if they differ.
func isResolvedType(t types.Type) bool {
	return t != nil && !containsInvalidType(t, map[types.Type]bool{})
}

func containsInvalidType(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if seen[t] {
		return false
	}
	seen[t] = true

	switch t := t.(type) {
	case *types.Basic:
		return t.Kind() == types.Invalid
	case *types.Pointer:
		return containsInvalidType(t.Elem(), seen)
	case *types.Slice:
		return containsInvalidType(t.Elem(), seen)
	case *types.Array:
		return containsInvalidType(t.Elem(), seen)
	case *types.Chan:
		return containsInvalidType(t.Elem(), seen)
	case *types.Map:
		return containsInvalidType(t.Key(), seen) || containsInvalidType(t.Elem(), seen)
	case *types.Signature:
		return containsInvalidType(t.Params(), seen) || containsInvalidType(t.Results(), seen)
	case *types.Tuple:
		for v := range t.Variables() {
			if containsInvalidType(v.Type(), seen) {
				return true
			}
		}
	case *types.Struct:
		for field := range t.Fields() {
			if containsInvalidType(field.Type(), seen) {
				return true
			}
		}
	case *types.Named:
		// Named types are compared by name, so only the type arguments matter.
		for arg := range t.TypeArgs().Types() {
			if containsInvalidType(arg, seen) {
				return true
			}
		}
	case *types.Interface:
		for method := range t.ExplicitMethods() {
			if containsInvalidType(method.Type(), seen) {
				return true
			}
		}
		for embedded := range t.EmbeddedTypes() {
			// Interfaces are compared by method sets, so the content of embedded named interfaces matters too.
			if containsInvalidType(embedded, seen) || containsInvalidType(embedded.Underlying(), seen) {
				return true
			}
		}
	}
	return false
}

func containsGoto(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BranchStmt:
			if n.Tok == token.GOTO {
				found = true
			}
		}
		return !found
	})
	return found
}
