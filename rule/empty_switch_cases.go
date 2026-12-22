package rule

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"slices"

	"github.com/mgechev/revive/lint"
)

// EmptySwitchCasesRule warns on empty case clauses followed by a non-empty one,
// a pattern that suggests the author expected the empty case to fall through.
type EmptySwitchCasesRule struct {
	checkTaglessSwitch bool // also lint switch statements without a tag
}

var _ lint.ConfigurableRule = (*EmptySwitchCasesRule)(nil)

// Configure validates the rule configuration, and configures the rule accordingly.
//
// Configuration implements the [lint.ConfigurableRule] interface.
func (r *EmptySwitchCasesRule) Configure(arguments lint.Arguments) error {
	r.checkTaglessSwitch = false

	if len(arguments) < 1 {
		return nil // use defaults
	}

	argKV, ok := arguments[0].(map[string]any)
	if !ok {
		return fmt.Errorf("invalid argument to the %s rule. Expecting a k,v map, got %T", r.Name(), arguments[0])
	}

	for k, v := range argKV {
		switch {
		case isRuleOption(k, "checkTaglessSwitch"):
			check, ok := v.(bool)
			if !ok {
				return fmt.Errorf("invalid configuration value for %q in %s rule; need bool but got %T", k, r.Name(), v)
			}
			r.checkTaglessSwitch = check
		default:
			return fmt.Errorf(`invalid argument %q for rule %s; expected "check-tagless-switch"`, k, r.Name())
		}
	}

	return nil
}

const (
	emptySwitchCaseMsg = `empty case clause does not fall through to the next one; ` +
		`merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty`
	emptyTypeSwitchCaseMsg = `empty case clause does not fall through to the next one; ` +
		`merge the cases (case x, y:), or add a comment if it is intentionally empty`
)

// Apply applies the rule to given file.
func (r *EmptySwitchCasesRule) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	var failures []lint.Failure
	comments := file.AST.Comments

	ast.Inspect(file.AST, func(n ast.Node) bool {
		var body *ast.BlockStmt
		msg := emptySwitchCaseMsg
		switch s := n.(type) {
		case *ast.SwitchStmt:
			if s.Tag == nil && !r.checkTaglessSwitch {
				return true // the order of tagless cases often matters: an empty case is a deliberate guard
			}
			body = s.Body
		case *ast.TypeSwitchStmt:
			body = s.Body
			msg = emptyTypeSwitchCaseMsg // fallthrough is not allowed in type switches
		default:
			return true
		}

		// runStart is the first clause of the current run of empty cases. A run is reported once, when
		// it leads to a non-empty case. Falling through to default would behave as if the empty cases
		// were omitted, so "case x: default: return" is a deliberate "ignore x" idiom.
		var runStart *ast.CaseClause
		for i, stmt := range body.List {
			cc, ok := stmt.(*ast.CaseClause)
			if !ok {
				continue
			}

			isDefault := cc.List == nil
			if len(cc.Body) > 0 {
				if runStart != nil && !isDefault {
					failures = append(failures, lint.Failure{
						Confidence: 0.8,
						Node:       runStart,
						Category:   lint.FailureCategoryLogic,
						Failure:    msg,
					})
				}
				runStart = nil
				continue
			}

			end := body.Rbrace
			if i+1 < len(body.List) {
				end = body.List[i+1].Pos()
			}

			switch {
			case isDefault, hasCommentIn(comments, cc.Colon, end):
				// An empty default can not be merged with a case, and a comment documents
				// the empty case as intentional, together with the ones right before it.
				runStart = nil
			case runStart == nil:
				runStart = cc
			}
		}

		return true
	})

	return failures
}

// hasCommentIn reports whether a comment group starts in the range [from, to).
// comments must be sorted by position, as [ast.File.Comments] is.
func hasCommentIn(comments []*ast.CommentGroup, from, to token.Pos) bool {
	i, _ := slices.BinarySearchFunc(comments, from, func(cg *ast.CommentGroup, pos token.Pos) int {
		return cmp.Compare(cg.Pos(), pos)
	})

	return i < len(comments) && comments[i].Pos() < to
}

// Name returns the rule name.
func (*EmptySwitchCasesRule) Name() string {
	return "empty-switch-cases"
}
