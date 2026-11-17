package rule

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/mgechev/revive/internal/astutils"
	"github.com/mgechev/revive/lint"
)

// UnclosedHTTPBodyRule spots HTTP responses whose body is never closed.
//
// The analysis is local to a function: a response returned by a call is considered handled if its body is closed
// or if the response (or its body) leaves the function, for example by being passed to another function, returned,
// or stored in a field. In the latter case the rule assumes that the receiver closes the body.
type UnclosedHTTPBodyRule struct{}

// Apply applies the rule to given file.
func (*UnclosedHTTPBodyRule) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	// On error the type information is partial, which is enough to check the calls whose types are known.
	file.Pkg.TypeCheck() //nolint:errcheck,gosec // G104: Errors unhandled

	w := &lintUnclosedHTTPBody{info: file.Pkg.TypesInfo(), pkg: file.Pkg, nopBodyFuncs: map[*types.Func]bool{}}
	for _, decl := range file.AST.Decls {
		w.checkDecl(decl)
	}

	slices.SortFunc(w.failures, func(a, b lint.Failure) int {
		return cmp.Or(cmp.Compare(a.Node.Pos(), b.Node.Pos()), cmp.Compare(a.Node.End(), b.Node.End()))
	})

	return w.failures
}

// Name returns the rule name.
func (*UnclosedHTTPBodyRule) Name() string {
	return "unclosed-http-body"
}

const unclosedHTTPBodyMessage = "response body must be closed"

type lintUnclosedHTTPBody struct {
	info     *types.Info
	pkg      *lint.Package
	failures []lint.Failure
	// decl is the top-level declaration being checked.
	decl ast.Decl
	// nopBodyFuncs caches, for functions of the package, if they return a response whose body does not need to be closed.
	nopBodyFuncs map[*types.Func]bool
}

// httpResponseProducer is a call that returns an *http.Response bound to a local variable.
type httpResponseProducer struct {
	call *ast.CallExpr
	lhs  *ast.Ident
	// block is the innermost block (or case clause) containing the call.
	block   ast.Node
	handled bool
}

// httpBodyReplacement is an assignment that replaces the body of a response with a no-op closer.
type httpBodyReplacement struct {
	assign *ast.AssignStmt
	// block is the innermost block (or case clause) containing the assignment.
	block ast.Node
}

// httpResponseUse is a use of a variable holding an *http.Response.
type httpResponseUse struct {
	pos token.Pos
	// lit is the innermost function literal enclosing the use, if any.
	lit *ast.FuncLit
	// deferredLit is the innermost deferred function literal enclosing the use, if any.
	// Its body runs when the enclosing function returns.
	deferredLit *ast.FuncLit
}

func (w *lintUnclosedHTTPBody) checkDecl(decl ast.Decl) {
	w.decl = decl
	producers := map[types.Object][]*httpResponseProducer{}

	walkWithStack(decl, func(node ast.Node, stack []ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}

		idx := w.responseIndex(call)
		if idx < 0 {
			return
		}

		obj, lhs, report := w.binding(call, idx, stack)
		switch {
		case report:
			w.addFailure(call)
		case obj != nil:
			producers[obj] = append(producers[obj], &httpResponseProducer{call: call, lhs: lhs, block: innermostBlock(stack)})
		}
	})

	for obj, prods := range producers {
		w.checkProducers(decl, obj, prods)
	}
}

// checkProducers reports the producers of the given variable whose response is not handled.
func (w *lintUnclosedHTTPBody) checkProducers(decl ast.Decl, obj types.Object, prods []*httpResponseProducer) {
	lhsIdents := map[*ast.Ident]bool{}
	for _, p := range prods {
		lhsIdents[p.lhs] = true
	}

	var uses []httpResponseUse
	var replacements []httpBodyReplacement
	walkWithStack(decl, func(node ast.Node, stack []ast.Node) {
		if assign, ok := node.(*ast.AssignStmt); ok && w.replacesBodyWithNop(assign, obj) {
			replacements = append(replacements, httpBodyReplacement{assign: assign, block: innermostBlock(stack)})
			return
		}

		id, ok := node.(*ast.Ident)
		isUse := ok && !lhsIdents[id] && w.info.Uses[id] == obj
		if isReturnOfNamedResult(stack, obj) || isUse && w.isResponseHandled(stack, map[types.Object]bool{obj: true}) {
			uses = append(uses, httpResponseUse{pos: node.Pos(), lit: innermostFuncLit(stack), deferredLit: innermostDeferredFuncLit(stack)})
		}
	})

	for _, use := range uses {
		for _, p := range prods {
			if useAppliesTo(use, p, prods) && !isBodyReplacedBefore(use, p, replacements) {
				p.handled = true
			}
		}
	}

	for _, p := range prods {
		if !p.handled {
			w.addFailure(p.call)
		}
	}
}

// useAppliesTo tells if the use of the variable may refer to the response returned by the producer.
//
// A use inside a function literal may run after a producer that follows the literal (e.g. a deferred closure),
// so it applies to such a producer. Otherwise it applies to a producer that precedes it,
// unless another producer between them always runs before the use, i.e. it is in a block that contains the use.
// Producers in other branches, like in
//
//	if cond {
//		resp, err = a()
//	} else {
//		resp, err = b()
//	}
//	defer resp.Body.Close()
//
// do not hide each other.
func useAppliesTo(use httpResponseUse, p *httpResponseProducer, prods []*httpResponseProducer) bool {
	if p.call.Pos() >= use.pos {
		return use.lit != nil && !containsNode(use.lit, p.call)
	}

	for _, other := range prods {
		between := other.call.Pos() > p.call.Pos() && other.call.Pos() < use.pos
		if between && containsPos(other.block, use.pos) {
			return false
		}
	}

	return true
}

// isBodyReplacedBefore tells if the body of the response returned by the producer is replaced by a no-op closer
// before the use runs, like in
//
//	resp.Body = io.NopCloser(bytes.NewReader(b))
//	defer resp.Body.Close()
//
// In that case the use does not close the original body, nor makes it escape.
// A deferred function literal runs when the function returns, so after any replacement outside of it.
// Replacements that may not run between the producer and the use, because they are in another branch, are ignored.
func isBodyReplacedBefore(use httpResponseUse, p *httpResponseProducer, replacements []httpBodyReplacement) bool {
	for _, r := range replacements {
		if r.assign.Pos() < p.call.End() || !containsPos(r.block, use.pos) && !containsPos(r.block, p.call.Pos()) {
			continue
		}

		if r.assign.End() <= use.pos {
			return true
		}

		lit := use.deferredLit
		if lit != nil && !containsNode(lit, r.assign) && !containsNode(lit, p.call) {
			return true
		}
	}

	return false
}

// replacesBodyWithNop tells if the assignment replaces the body of the response held by the variable
// with a body that does not need to be closed, like [io.NopCloser].
func (w *lintUnclosedHTTPBody) replacesBodyWithNop(assign *ast.AssignStmt, obj types.Object) bool {
	return slices.ContainsFunc(w.nopBodyTargets(assign), func(x ast.Expr) bool {
		id, ok := ast.Unparen(x).(*ast.Ident)
		return ok && w.info.Uses[id] == obj
	})
}

// nopBodyTargets returns the expressions X of the assignments of a body that does not need to be closed to X.Body
// in the given assignment statement.
func (w *lintUnclosedHTTPBody) nopBodyTargets(assign *ast.AssignStmt) []ast.Expr {
	if len(assign.Lhs) != len(assign.Rhs) {
		return nil
	}

	var targets []ast.Expr
	for i, lhs := range assign.Lhs {
		sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
		if ok && sel.Sel.Name == "Body" && w.isNopBody(assign.Rhs[i]) {
			targets = append(targets, sel.X)
		}
	}

	return targets
}

// isNopBody tells if the expression is a body that does not need to be closed: a call to [io.NopCloser] or [http.NoBody].
func (w *lintUnclosedHTTPBody) isNopBody(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		fn := w.calleeFunc(e)
		if fn == nil {
			return false
		}
		name := fn.FullName()
		return name == "io.NopCloser" || name == "io/ioutil.NopCloser"
	case *ast.SelectorExpr:
		v, ok := w.info.Uses[e.Sel].(*types.Var)
		return ok && v.Pkg() != nil && v.Pkg().Path() == "net/http" && v.Name() == "NoBody"
	}

	return false
}

// calleeFunc returns the function or method called, or nil if it is not statically known.
func (w *lintUnclosedHTTPBody) calleeFunc(call *ast.CallExpr) *types.Func {
	var id *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
	case *ast.IndexExpr: // generic function instantiation
		id = identOf(fun.X)
	case *ast.IndexListExpr:
		id = identOf(fun.X)
	}

	if id == nil {
		return nil
	}

	fn, ok := w.info.Uses[id].(*types.Func)
	if !ok {
		return nil
	}

	return fn.Origin()
}

func identOf(expr ast.Expr) *ast.Ident {
	switch e := expr.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

// httpBodyKind tells what is known about the body of a response.
// The kinds are ordered: the kind of a response that may have several bodies is the greatest one.
type httpBodyKind int

const (
	httpBodyNone httpBodyKind = iota // no response, or a response without body
	httpBodyNop                      // the body does not need to be closed, like [io.NopCloser]
	httpBodyReal                     // the body must be closed, or is unknown
)

// returnsNopBody tells if the call is to a function of the package that always returns a response
// with a body that does not need to be closed, like a helper that reads and closes the body, then returns
// the response with its body replaced by [io.NopCloser].
// Functions declared in other packages are not analyzed.
func (w *lintUnclosedHTTPBody) returnsNopBody(call *ast.CallExpr) bool {
	fn := w.calleeFunc(call)
	if fn == nil || fn.Pkg() != w.pkg.TypesPkg() {
		return false
	}

	if result, ok := w.nopBodyFuncs[fn]; ok {
		return result
	}

	w.nopBodyFuncs[fn] = false // for recursive functions
	result := w.returnedBodyKind(fn) == httpBodyNop
	w.nopBodyFuncs[fn] = result
	return result
}

// returnedBodyKind returns the kind of body of the responses returned by the function.
func (w *lintUnclosedHTTPBody) returnedBodyKind(fn *types.Func) httpBodyKind {
	decl := w.funcDecl(fn)
	results := fn.Signature().Results()
	idx := httpResponseIndex(results)
	if decl == nil || decl.Body == nil || idx < 0 {
		return httpBodyReal
	}

	kind := httpBodyNone
	walkWithStack(decl.Body, func(node ast.Node, stack []ast.Node) {
		ret, ok := node.(*ast.ReturnStmt)
		if !ok || innermostFuncLit(stack) != nil {
			return
		}

		switch len(ret.Results) {
		case 0:
			kind = max(kind, w.varBodyKind(decl.Body, results.At(idx), ret.Pos()))
		case results.Len():
			kind = max(kind, w.responseBodyKind(decl.Body, ret.Results[idx], ret.Pos()))
		default: // return f()
			kind = max(kind, w.responseBodyKind(decl.Body, ret.Results[0], ret.Pos()))
		}
	})

	return kind
}

// responseBodyKind returns the kind of body of the response the expression evaluates to
// at the given position of the function body.
func (w *lintUnclosedHTTPBody) responseBodyKind(body *ast.BlockStmt, expr ast.Expr, pos token.Pos) httpBodyKind {
	switch e := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr: // &resp
		return w.responseBodyKind(body, e.X, pos)
	case *ast.StarExpr:
		return w.responseBodyKind(body, e.X, pos)
	case *ast.CompositeLit:
		return w.literalBodyKind(e)
	case *ast.CallExpr:
		isNew := w.info.Types[e.Fun].IsBuiltin() && len(e.Args) == 1 && w.info.Types[e.Args[0]].IsType()
		switch {
		case isNew: // a zero response has no body
			return httpBodyNone
		case w.isNoopBodyCall(e) || w.returnsNopBody(e):
			return httpBodyNop
		}
	case *ast.Ident:
		if w.info.Types[e].IsNil() {
			return httpBodyNone
		}
		if v, ok := w.info.ObjectOf(e).(*types.Var); ok {
			return w.varBodyKind(body, v, pos)
		}
	}

	return httpBodyReal
}

// literalBodyKind returns the kind of body of an [http.Response] literal.
func (w *lintUnclosedHTTPBody) literalBodyKind(lit *ast.CompositeLit) httpBodyKind {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return httpBodyReal
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Body" {
			return w.bodyKind(kv.Value)
		}
	}

	return httpBodyNone
}

// bodyKind returns the kind of the body the expression evaluates to.
func (w *lintUnclosedHTTPBody) bodyKind(expr ast.Expr) httpBodyKind {
	switch {
	case w.info.Types[expr].IsNil():
		return httpBodyNone
	case w.isNopBody(expr):
		return httpBodyNop
	}
	return httpBodyReal
}

// varBodyKind returns the kind of body of the response held by the variable at the given position of the function body.
//
// An assignment is ignored if a later one always overrides it before the position is reached,
// i.e. the later one is in a block that contains the first assignment or the position.
func (w *lintUnclosedHTTPBody) varBodyKind(body *ast.BlockStmt, v *types.Var, pos token.Pos) httpBodyKind {
	type assignment struct {
		pos   token.Pos
		block ast.Node
		kind  httpBodyKind
	}

	var assignments []assignment
	switch v.Kind() {
	case types.LocalVar, types.ResultVar:
	default: // the variable is set outside of the function
		assignments = append(assignments, assignment{pos: v.Pos(), kind: httpBodyReal})
	}

	walkWithStack(body, func(node ast.Node, stack []ast.Node) {
		if node.End() > pos {
			return
		}
		if kind, ok := w.assignedBodyKind(body, node, v); ok {
			assignments = append(assignments, assignment{pos: node.Pos(), block: innermostBlock(stack), kind: kind})
		}
	})

	result := httpBodyNone
	for i, a := range assignments {
		overridden := slices.ContainsFunc(assignments[i+1:], func(later assignment) bool {
			return containsPos(later.block, a.pos) || containsPos(later.block, pos)
		})
		if !overridden {
			result = max(result, a.kind)
		}
	}

	return result
}

// assignedBodyKind returns the kind of body that the statement gives to the response held by the variable,
// by assigning either the variable or its Body field. The boolean result is false if it assigns neither.
func (w *lintUnclosedHTTPBody) assignedBodyKind(body *ast.BlockStmt, stmt ast.Node, v *types.Var) (httpBodyKind, bool) {
	var lhs, rhs []ast.Expr
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		lhs, rhs = s.Lhs, s.Rhs
	case *ast.ValueSpec:
		lhs, rhs = identsToExprs(s.Names), s.Values
	}

	for i, target := range lhs {
		if len(rhs) == 0 {
			break // declaration without value
		}
		value := rhs[min(i, len(rhs)-1)] // the same call for all the targets in `resp, err := f()`

		switch t := ast.Unparen(target).(type) {
		case *ast.Ident:
			if w.info.ObjectOf(t) == v {
				return w.responseBodyKind(body, value, stmt.Pos()), true
			}
		case *ast.SelectorExpr:
			id, ok := ast.Unparen(t.X).(*ast.Ident)
			if ok && t.Sel.Name == "Body" && w.info.Uses[id] == v {
				return w.bodyKind(value), true
			}
		}
	}

	return httpBodyNone, false
}

// funcDecl returns the declaration of the function in the package, or nil if it is not found.
func (w *lintUnclosedHTTPBody) funcDecl(fn *types.Func) *ast.FuncDecl {
	for _, file := range w.pkg.Files() {
		if file.AST == nil || file.AST.Pos() > fn.Pos() || fn.Pos() >= file.AST.End() {
			continue
		}
		for _, decl := range file.AST.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && w.info.Defs[fd.Name] == fn {
				return fd
			}
		}
	}

	return nil
}

// responseIndex returns the position of the *http.Response in the results of the call, or -1 if there is none.
func (w *lintUnclosedHTTPBody) responseIndex(call *ast.CallExpr) int {
	fun, ok := w.info.Types[call.Fun]
	if !ok || fun.IsType() || fun.IsBuiltin() || w.isNoopBodyCall(call) || w.returnsNopBody(call) {
		return -1
	}

	switch t := w.info.TypeOf(call).(type) {
	case *types.Tuple:
		return httpResponseIndex(t)
	default:
		if isHTTPResponse(t) {
			return 0
		}
	}

	return -1
}

// isNoopBodyCall tells if the call returns a response whose body does not need to be closed.
func (w *lintUnclosedHTTPBody) isNoopBodyCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	fn, ok := w.info.Uses[sel.Sel].(*types.Func)
	return ok && fn.FullName() == "(*net/http/httptest.ResponseRecorder).Result"
}

// binding returns the local variable the response of the call is assigned to, and its identifier.
// The boolean result is true when the response is discarded and must be reported.
// A nil object and a false boolean mean that the response escapes the analysis and is considered handled.
func (w *lintUnclosedHTTPBody) binding(call *ast.CallExpr, idx int, stack []ast.Node) (types.Object, *ast.Ident, bool) {
	var target ast.Expr
	switch parent := parentOf(stack).(type) {
	case *ast.ExprStmt, *ast.DeferStmt, *ast.GoStmt:
		return nil, nil, true
	case *ast.AssignStmt:
		target = assignTarget(parent.Lhs, parent.Rhs, call, idx)
	case *ast.ValueSpec:
		target = assignTarget(identsToExprs(parent.Names), parent.Values, call, idx)
	default:
		return nil, nil, false
	}

	id, ok := target.(*ast.Ident)
	if !ok {
		return nil, nil, false
	}

	if id.Name == "_" {
		return nil, nil, true
	}

	obj := w.info.ObjectOf(id)
	if obj == nil || obj.Pkg() == nil || obj.Parent() == obj.Pkg().Scope() {
		return nil, nil, false // package-level variables are not checked
	}

	return obj, id, false
}

// assignTarget returns the left-hand side expression that receives the response returned by the call.
func assignTarget(lhs, rhs []ast.Expr, call *ast.CallExpr, idx int) ast.Expr {
	if len(rhs) == 1 && len(lhs) > 1 {
		if idx < len(lhs) {
			return lhs[idx]
		}
		return nil
	}

	for i, r := range rhs {
		if r == call && i < len(lhs) {
			return lhs[i]
		}
	}

	return nil
}

// handledFunc tells if the use of a variable or body (the last node of the stack) closes the body of the response
// or makes it escape the function. The visited variables are not followed again.
type handledFunc func(stack []ast.Node, visited map[types.Object]bool) bool

// isResponseHandled tells if the use of a response variable (the last node of the stack) closes its body
// or makes the response escape the function.
func (w *lintUnclosedHTTPBody) isResponseHandled(stack []ast.Node, visited map[types.Object]bool) bool {
	path := w.sameValuePath(stack)
	resp := path[len(path)-1]
	switch parent := parentOf(path).(type) {
	case *ast.SelectorExpr:
		selPath := path[:len(path)-1]
		if w.isResponseWriteCall(selPath) {
			return true // Response.Write closes the body after sending it
		}
		if parent.Sel.Name != "Body" {
			return false // other fields and methods, like resp.StatusCode
		}
		return w.isBodyHandled(selPath, visited)
	case *ast.CallExpr:
		// passing the response to an interface parameter, like in fmt.Print(resp), does not close the body
		return w.isArgHandled(parent, resp, func(t types.Type) bool { return !types.IsInterface(t) })
	case *ast.AssignStmt:
		return w.isAliasHandled(parent.Lhs, parent.Rhs, resp, visited, w.isResponseHandled)
	case *ast.ValueSpec:
		return w.isAliasHandled(identsToExprs(parent.Names), parent.Values, resp, visited, w.isResponseHandled)
	case *ast.BinaryExpr, *ast.SwitchStmt, *ast.CaseClause:
		return false // comparisons
	}

	// returned, sent, stored in a composite literal, address taken, ...
	return true
}

// isResponseWriteCall tells if the selector (the last node of the stack) is a call to [http.Response.Write].
func (w *lintUnclosedHTTPBody) isResponseWriteCall(stack []ast.Node) bool {
	sel, ok := stack[len(stack)-1].(*ast.SelectorExpr)
	if !ok {
		return false
	}

	path := w.sameValuePath(stack)
	call, ok := parentOf(path).(*ast.CallExpr)
	if !ok || call.Fun != path[len(path)-1] {
		return false
	}

	fn, ok := w.info.Uses[sel.Sel].(*types.Func)
	return ok && fn.FullName() == "(*net/http.Response).Write"
}

// isBodyHandled tells if the use of a response body (the last node of the stack) closes it
// or makes it escape the function.
func (w *lintUnclosedHTTPBody) isBodyHandled(stack []ast.Node, visited map[types.Object]bool) bool {
	path := w.sameValuePath(stack)
	body := path[len(path)-1]
	switch parent := parentOf(path).(type) {
	case *ast.SelectorExpr:
		return parent.Sel.Name == "Close"
	case *ast.CallExpr:
		return w.isArgHandled(parent, body, hasCloseMethod)
	case *ast.AssignStmt:
		return w.isAliasHandled(parent.Lhs, parent.Rhs, body, visited, w.isBodyHandled)
	case *ast.ValueSpec:
		return w.isAliasHandled(identsToExprs(parent.Names), parent.Values, body, visited, w.isBodyHandled)
	case *ast.BinaryExpr, *ast.SwitchStmt, *ast.CaseClause:
		return false // comparisons
	}

	// returned, sent, stored in a composite literal, ...
	return true
}

// sameValuePath returns the stack up to the outermost expression that has the same value as its last node,
// skipping parentheses, dereferences and type conversions, like in `io.Reader((resp.Body))`.
func (w *lintUnclosedHTTPBody) sameValuePath(stack []ast.Node) []ast.Node {
	path := stack
	for {
		switch parent := parentOf(path).(type) {
		case *ast.ParenExpr, *ast.StarExpr:
			// always the same value, keep climbing
		case *ast.CallExpr:
			if fun, ok := w.info.Types[parent.Fun]; !ok || !fun.IsType() {
				return path
			}
		default:
			return path
		}
		path = path[:len(path)-1]
	}
}

// isArgHandled tells if the function called is assumed to close the body it receives through the argument.
// It depends on the type of the parameter, checked by closes.
func (w *lintUnclosedHTTPBody) isArgHandled(call *ast.CallExpr, arg ast.Node, closes func(types.Type) bool) bool {
	if call.Fun == arg {
		return false
	}

	if w.info.Types[call.Fun].IsBuiltin() {
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		return !ok || id.Name != "print" && id.Name != "println" // the others, like append, store the argument
	}

	t := argParamType(w.info, call, arg)
	return t == nil || t == types.Typ[types.Invalid] || closes(t)
}

// isAliasHandled checks the variable that receives the response or its body in an assignment or declaration,
// like in `body := resp.Body`.
func (w *lintUnclosedHTTPBody) isAliasHandled(
	lhs, rhs []ast.Expr, value ast.Node, visited map[types.Object]bool, isHandled handledFunc,
) bool {
	if isInExprs(value, lhs) {
		return false // the variable is assigned, not used
	}

	var target ast.Expr
	for i, r := range rhs {
		if r == value && i < len(lhs) {
			target = lhs[i]
		}
	}

	id, ok := target.(*ast.Ident)
	if !ok {
		return true // stored in a field, a map, ...
	}

	if id.Name == "_" {
		return false
	}

	obj := w.info.ObjectOf(id)
	if obj == nil || obj.Pkg() == nil || obj.Parent() == obj.Pkg().Scope() {
		return true // stored in a package-level variable
	}

	if visited[obj] {
		return false
	}
	visited[obj] = true

	handled := false
	walkWithStack(w.decl, func(node ast.Node, stack []ast.Node) {
		if handled {
			return
		}
		id, ok := node.(*ast.Ident)
		isUse := ok && w.info.Uses[id] == obj
		handled = isReturnOfNamedResult(stack, obj) || isUse && isHandled(stack, visited)
	})

	return handled
}

// isReturnOfNamedResult tells if the last node of the stack is a return statement without operands
// in a function that has the variable as a named result.
func isReturnOfNamedResult(stack []ast.Node, obj types.Object) bool {
	ret, ok := stack[len(stack)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) > 0 {
		return false
	}

	for _, node := range slices.Backward(stack) {
		var results *ast.FieldList
		switch fn := node.(type) {
		case *ast.FuncLit:
			results = fn.Type.Results
		case *ast.FuncDecl:
			results = fn.Type.Results
		default:
			continue
		}
		return results != nil && results.Pos() <= obj.Pos() && obj.Pos() < results.End()
	}

	return false
}

// argParamType returns the type of the parameter that receives the argument, or nil if it cannot be determined.
func argParamType(info *types.Info, call *ast.CallExpr, arg ast.Node) types.Type {
	funType := info.TypeOf(call.Fun)
	if funType == nil {
		return nil
	}
	sig, ok := funType.Underlying().(*types.Signature)
	if !ok {
		return nil
	}

	idx := -1
	for i, a := range call.Args {
		if a == arg {
			idx = i
			break
		}
	}

	params := sig.Params()
	if idx < 0 || params.Len() == 0 {
		return nil
	}

	if sig.Variadic() && idx >= params.Len()-1 {
		last := params.At(params.Len() - 1).Type()
		if call.Ellipsis.IsValid() {
			return last
		}
		if s, ok := last.(*types.Slice); ok {
			return s.Elem()
		}
		return nil
	}

	if idx >= params.Len() {
		return nil
	}

	return params.At(idx).Type()
}

func hasCloseMethod(t types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "Close")
	_, ok := obj.(*types.Func)
	return ok
}

func isHTTPResponse(t types.Type) bool {
	return astutils.IsPointerToPkgDotType(types.Unalias(t), "net/http", "Response")
}

// httpResponseIndex returns the position of the *http.Response in the tuple, or -1 if there is none.
func httpResponseIndex(tuple *types.Tuple) int {
	for i := range tuple.Len() {
		if isHTTPResponse(tuple.At(i).Type()) {
			return i
		}
	}
	return -1
}

func identsToExprs(idents []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, len(idents))
	for i, id := range idents {
		exprs[i] = id
	}
	return exprs
}

func isInExprs(node ast.Node, exprs []ast.Expr) bool {
	return slices.ContainsFunc(exprs, func(e ast.Expr) bool { return e == node })
}

func parentOf(stack []ast.Node) ast.Node {
	if len(stack) < 2 {
		return nil
	}
	return stack[len(stack)-2]
}

// innermostBlock returns the innermost node of the stack whose content is executed conditionally or separately:
// a block statement, a case clause, an `else if`, or the post statement of a loop.
func innermostBlock(stack []ast.Node) ast.Node {
	for i, node := range slices.Backward(stack) {
		switch n := node.(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return n
		}

		if i == 0 {
			break
		}
		switch parent := stack[i-1].(type) {
		case *ast.IfStmt:
			if parent.Else == node {
				return node
			}
		case *ast.ForStmt:
			if parent.Post == node {
				return node
			}
		}
	}
	return nil
}

// innermostDeferredFuncLit returns the innermost deferred function literal of the stack, like in `defer func() { ... }()`.
func innermostDeferredFuncLit(stack []ast.Node) *ast.FuncLit {
	for i := len(stack) - 1; i >= 2; i-- {
		lit, ok := stack[i].(*ast.FuncLit)
		if !ok {
			continue
		}
		call, ok := stack[i-1].(*ast.CallExpr)
		if !ok || call.Fun != lit {
			continue
		}
		if _, ok := stack[i-2].(*ast.DeferStmt); ok {
			return lit
		}
	}
	return nil
}

// containsPos tells if the position is inside the node, which may be nil.
func containsPos(node ast.Node, pos token.Pos) bool {
	return node != nil && node.Pos() <= pos && pos < node.End()
}

func containsNode(outer, inner ast.Node) bool {
	return outer.Pos() <= inner.Pos() && inner.End() <= outer.End()
}

func innermostFuncLit(stack []ast.Node) *ast.FuncLit {
	for _, node := range slices.Backward(stack) {
		if lit, ok := node.(*ast.FuncLit); ok {
			return lit
		}
	}
	return nil
}

// walkWithStack calls fn for every node under root, along with the path from root to the node (the node included).
func walkWithStack(root ast.Node, fn func(node ast.Node, stack []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, node)
		fn(node, stack)
		return true
	})
}

func (w *lintUnclosedHTTPBody) addFailure(call *ast.CallExpr) {
	w.failures = append(w.failures, lint.Failure{
		Category:   lint.FailureCategoryBadPractice,
		Confidence: 0.8,
		Node:       call,
		Failure:    unclosedHTTPBodyMessage,
	})
}
