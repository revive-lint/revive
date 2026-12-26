// Test of cognitive complexity.

// Package pkg ...
package pkg

import (
	"fmt"
	ast "go/ast"
	"log"
	"testing"

	"k8s.io/klog"
)

// Test IF and Boolean expr
func f(x int) bool { // MATCH /function f has cognitive complexity 3 (> max enabled 0)/
	if x > 0 && true || false { // +3
		return true
	} else {
		log.Printf("non-positive x: %d", x)
	}
	return false
}

// Test IF
func g(f func() bool) string { // MATCH /function g has cognitive complexity 1 (> max enabled 0)/
	if ok := f(); ok { // +1
		return "it's okay"
	} else {
		return "it's NOT okay!"
	}
}

// Test Boolean expr
func h(a, b, c, d, e, f bool) bool { // MATCH /function h has cognitive complexity 3 (> max enabled 0)/
	return a && b && c || d || e && f // +3
}

func i(a, b, c, d, e, f bool) bool { // MATCH /function i has cognitive complexity 2 (> max enabled 0)/
	result := a && b && c || d || e // +2
	return result
}

func j(a, b, c, d, e, f bool) bool { // MATCH /function j has cognitive complexity 2 (> max enabled 0)/
	result := z(a && !(b && c)) // +2
	return result
}

func j1(a, b, c, d, e, f bool) bool { // MATCH /function j1 has cognitive complexity 2 (> max enabled 0)/
	return (a && !(b < 2) || c)
}

// Test Switch expr
func k(a, b, c, d, e, f bool) bool { // MATCH /function k has cognitive complexity 1 (> max enabled 0)/
	switch expr { // +1
	case cond1:
	case cond2:
	default:
	}

	return result
}

// Test nesting FOR expr + nested IF
func l() { // MATCH /function l has cognitive complexity 6 (> max enabled 0)/
	for i := 1; i <= max; i++ { // +1
		for j := 2; j < i; j++ { // +1 +1(nesting)
			if i%j == 0 { // +1 +2(nesting)
				continue
			}
		}

		total += i
	}
	return total
}

// Test nesting IF
func m() { // MATCH /function m has cognitive complexity 6 (> max enabled 0)/
	if i <= max { // +1
		if j < i { // +1 +1(nesting)
			if i%j == 0 { // +1 +2(nesting)
				return 0
			}
		}

		total += i
	}
	return total
}

// Test nesting IF + nested FOR
func n() { // MATCH /function n has cognitive complexity 6 (> max enabled 0)/
	if i > max { // +1
		for j := 2; j < i; j++ { // +1 +1(nesting)
			if i%j == 0 { // +1 +2(nesting)
				continue
			}
		}

		total += i
	}
	return total
}

// Test nesting
func o() { // MATCH /function o has cognitive complexity 12 (> max enabled 0)/
	if i > max { // +1
		if j < i { // +1 +1(nesting)
			if i%j == 0 { // +1 +2(nesting)
				return
			}
		}

		total += i
	}

	if i > max { // +1
		if j < i { // +1 +1(nesting)
			if i%j == 0 { // +1 +2(nesting)
				return
			}
		}

		total += i
	}
}

// Tests TYPE SWITCH
func p() { // MATCH /function p has cognitive complexity 1 (> max enabled 0)/
	switch n := n.(type) { // +1
	case *ast.IfStmt:
		targets := []ast.Node{n.Cond, n.Body, n.Else}
		v.walk(targets...)
		return nil
	case *ast.ForStmt:
		v.walk(n.Body)
		return nil
	case *ast.TypeSwitchStmt:
		v.walk(n.Body)
		return nil
	case *ast.BinaryExpr:
		v.complexity += v.binExpComplexity(n)
		return nil
	}
}

// Test RANGE
func q() { // MATCH /function q has cognitive complexity 1 (> max enabled 0)/
	for _, t := range targets { // +1
		ast.Walk(v, t)
	}
}

// Tests SELECT
func r() { // MATCH /function r has cognitive complexity 1 (> max enabled 0)/
	select { // +1
	case c <- x:
		x, y = y, x+y
	case <-quit:
		fmt.Println("quit")
		return
	}
}

// Test jump to label
func s() { // MATCH /function s has cognitive complexity 3 (> max enabled 0)/
FirstLoop:
	for i := 0; i < 10; i++ { // +1
		break
	}
	for i := 0; i < 10; i++ { // +1
		break FirstLoop // +1
	}
}

func t() { // MATCH /function t has cognitive complexity 2 (> max enabled 0)/
FirstLoop:
	for i := 0; i < 10; i++ { // +1
		goto FirstLoop // +1
	}
}

func u() { // MATCH /function u has cognitive complexity 3 (> max enabled 0)/
FirstLoop:
	for i := 0; i < 10; i++ { // +1
		continue
	}
	for i := 0; i < 10; i++ { // +1
		continue FirstLoop // +1
	}
}

// Tests FUNC LITERAL
func v() { // MATCH /function v has cognitive complexity 2 (> max enabled 0)/
	myFunc := func(b bool) {
		if b { // +1 +1(nesting)

		}
	}
}

func v() {
	t.Run(tc.desc, func(t *testing.T) {})
}

func w() { // MATCH /function w has cognitive complexity 3 (> max enabled 0)/
	defer func(b bool) {
		if b { // +1 +1(nesting)

		}
	}(false || true) // +1
}

// Test from Cognitive Complexity white paper
func sumOfPrimes(max int) int { // MATCH /function sumOfPrimes has cognitive complexity 7 (> max enabled 0)/
	total := 0
OUT:
	for i := 1; i <= max; i++ { // +1
		for j := 2; j < i; j++ { // +1 +1(nesting)
			if i%j == 0 { // +1 +2(nesting)
				continue OUT // +1
			}
		}

		total += i
	}
	return total
}

// Test from K8S
func (m *Migrator) MigrateIfNeeded(target *EtcdVersionPair) error { // MATCH /function (*Migrator).MigrateIfNeeded has cognitive complexity 18 (> max enabled 0)/
	klog.Infof("Starting migration to %s", target)
	err := m.dataDirectory.Initialize(target)
	if err != nil { // +1
		return fmt.Errorf("failed to initialize data directory %s: %v", m.dataDirectory.path, err)
	}

	var current *EtcdVersionPair
	vfExists, err := m.dataDirectory.versionFile.Exists()
	if err != nil { // +1
		return err
	}
	if vfExists { // +1
		current, err = m.dataDirectory.versionFile.Read()
		if err != nil { // +1 +1
			return err
		}
	} else {
		return fmt.Errorf("existing data directory '%s' is missing version.txt file, unable to migrate", m.dataDirectory.path)
	}

	for { // +1
		klog.Infof("Converging current version '%s' to target version '%s'", current, target)
		currentNextMinorVersion := &EtcdVersion{}
		switch { // +1 +1
		case current.version.MajorMinorEquals(target.version) || currentNextMinorVersion.MajorMinorEquals(target.version): // +1
			klog.Infof("current version '%s' equals or is one minor version previous of target version '%s' - migration complete", current, target)
			err = m.dataDirectory.versionFile.Write(target)
			if err != nil { // +1 +2
				return fmt.Errorf("failed to write version.txt to '%s': %v", m.dataDirectory.path, err)
			}
			return nil
		case current.storageVersion == storageEtcd2 && target.storageVersion == storageEtcd3: // +1
			return fmt.Errorf("upgrading from etcd2 storage to etcd3 storage is not supported")
		case current.version.Major == 3 && target.version.Major == 2: // +1
			return fmt.Errorf("downgrading from etcd 3.x to 2.x is not supported")
		case current.version.Major == target.version.Major && current.version.Minor < target.version.Minor: // +1
			stepVersion := m.cfg.supportedVersions.NextVersionPair(current)
			klog.Infof("upgrading etcd from %s to %s", current, stepVersion)
			current, err = m.minorVersionUpgrade(current, stepVersion)
		case current.version.Major == 3 && target.version.Major == 3 && current.version.Minor > target.version.Minor: // +1
			klog.Infof("rolling etcd back from %s to %s", current, target)
			current, err = m.rollbackEtcd3MinorVersion(current, target)
		}
		if err != nil { // +1 +1
			return err
		}
	}
}

// no regression test for issue #451
func myFunc()

// Recursive functions
func Walk(t *Tree, ch chan int) { // MATCH /function Walk has cognitive complexity 3 (> max enabled 0)/
	if t == nil { // +1
		return
	}
	Walk(t.Left, ch) // +1
	ch <- t.Value
	Walk(t.Right, ch) // +1
}

// Test if-else if chains
func chainedIfElse(a, b, c, d bool) { // MATCH /function chainedIfElse has cognitive complexity 4 (> max enabled 0)/
	if a { // +1
		foo()
	} else if b && c { // +2
		bar()
	} else if d { // +1
		baz()
	} else {
		qux()
	}
}

// Test function literals: they increment the nesting level but not the complexity
func nestedFuncLit(tests []func() bool) { // MATCH /function nestedFuncLit has cognitive complexity 4 (> max enabled 0)/
	for _, tt := range tests { // +1
		t.Run("", func() { // nesting only
			if tt() { // +1 +2(nesting)
			}
		})
	}
}

// Test function literals in the header of a statement: the header is not nested in the statement
func funcLitInIfInit() error { // MATCH /function funcLitInIfInit has cognitive complexity 6 (> max enabled 0)/
	if err := db.View(func() error {
		for { // +1 +1(nesting)
			if a { // +1 +2(nesting)
				return nil
			}
		}
	}); err != nil { // +1
		return err
	}
	return nil
}

func funcLitInIfCond(xs []int) { // MATCH /function funcLitInIfCond has cognitive complexity 5 (> max enabled 0)/
	if len(xs) == 0 || slices.ContainsFunc(xs, func(x int) bool { // +1, +1 for ||
		if x > 0 { // +1 +1(nesting)
			return true
		}
		return x < -10 && x > -20 // +1
	}) {
		return
	}
}

func funcLitInElseIf() { // MATCH /function funcLitInElseIf has cognitive complexity 4 (> max enabled 0)/
	if a { // +1
	} else if err := try(func() { // +1
		if b { // +1 +1(nesting)
		}
	}); err != nil {
	}
}

func funcLitInFor() { // MATCH /function funcLitInFor has cognitive complexity 8 (> max enabled 0)/
	for i := first(func() {
		if a { // +1 +1(nesting)
		}
	}); i < 10; i = next(func() { // +1
		if a { // +1 +1(nesting)
		}
	}) {
		if a { // +1 +1(nesting)
			break
		}
	}
	for range 10 { // +1
	}
}

func funcLitInRange(xs []int) { // MATCH /function funcLitInRange has cognitive complexity 3 (> max enabled 0)/
	for range filter(xs, func(x int) bool { // +1
		if x > 0 { // +1 +1(nesting)
			return true
		}
		return false
	}) {
	}
}

func funcLitInSwitch() { // MATCH /function funcLitInSwitch has cognitive complexity 5 (> max enabled 0)/
	switch x := first(func() { // +1
		if a { // +1 +1(nesting)
		}
	}); try(func() {
		if a { // +1 +1(nesting)
		}
	}) {
	case x:
	}
}

func funcLitInTypeSwitch() { // MATCH /function funcLitInTypeSwitch has cognitive complexity 5 (> max enabled 0)/
	switch x := first(func() { // +1
		if a { // +1 +1(nesting)
		}
	}); y := try(func() {
		if a { // +1 +1(nesting)
		}
	}).(type) {
	case int:
	}
}

// Test bool operators in the header of a statement
func boolOpInHeader(a, b, c bool) { // MATCH /function boolOpInHeader has cognitive complexity 4 (> max enabled 0)/
	if x := a && b; x { // +1, +1 for &&
	}
	switch a || b || c { // +1, +1 for ||
	}
}

// Test recursive calls in expressions and headers
func fib(n int) int { // MATCH /function fib has cognitive complexity 3 (> max enabled 0)/
	if n < 2 { // +1
		return n
	}
	return fib(n-1) + fib(n-2) // +2
}

func visit(n *Tree) error { // MATCH /function visit has cognitive complexity 4 (> max enabled 0)/
	for _, c := range n.Children { // +1
		if err := visit(c); err != nil { // +1(recursion), +1 +1(nesting)
			return err
		}
	}
	return nil
}

// A method calling a function with the same name is not recursive
func (q *queue) len() int {
	return len(q.elts) - q.pos
}

func (q *queue) close() {
	close(q.ch)
}
