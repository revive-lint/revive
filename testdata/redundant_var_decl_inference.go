// Cases for inferring the type the variable would get without its var declaration.

package fixtures

import (
	"math"

	"example.com/missing"
)

type level int

type enabled bool

func identity[T any](v T) T { return v }

func unresolved() (map[string]missing.A, error) { return nil, nil }

type unresolvedAlias = map[string]missing.B

type unresolvedInterface interface{ missing.C }

func anyValue() (interface{}, error) { return nil, nil }

// Reported cases.

func funcTypeConversion() {
	var f func(int) // MATCH /redundant declaration of "f": it is redeclared by := on line 29; remove the var declaration/
	f, n := (func(int))(nil), 1
	_, _ = f, n
}

func makeFuncSlice() {
	var fs []func() // MATCH /redundant declaration of "fs": it is redeclared by := on line 35; remove the var declaration/
	fs, n := make([]func(), 0), 1
	_, _ = fs, n
}

func funcLiteral() {
	var f func() int // MATCH /redundant declaration of "f": it is redeclared by := on line 41; remove the var declaration/
	f, n := func() int { return 1 }, 1
	_, _ = f, n
}

func comparison(a, b int) {
	var ok bool // MATCH /redundant declaration of "ok": it is redeclared by := on line 47; remove the var declaration/
	ok, n := a == b && !(a > 1), 1
	_, _ = ok, n
}

func constants(x int64) {
	var a float64 // MATCH /redundant declaration of "a": it is redeclared by := on line 54; remove the var declaration/
	var b float64 // MATCH /redundant declaration of "b": it is redeclared by := on line 54; remove the var declaration/
	a, b, n := 1+2.5, -math.Pi, 1
	var c int64 // MATCH /redundant declaration of "c": it is redeclared by := on line 56; remove the var declaration/
	c, m := 2*x, 1
	_, _, _, _, _ = a, b, c, n, m
}

func commaOkValue(m map[string]level) {
	var v level // MATCH /redundant declaration of "v": it is redeclared by := on line 62; remove the var declaration/
	v, ok := m["k"]
	_, _ = v, ok
}

// Not reported cases.

func comparisonOfFuncLiteralCall() {
	var f enabled
	f, x := (func() int { return 1 })() == 1, 2
	_, _ = f, x
}

func constantsToOtherTypes(s uint) {
	var a level
	a, n := 1<<s, 1
	var b float32
	b, m := math.Pi, 1
	var c float32
	c, k := max(1, 2), 1
	var d enabled
	d, l := !true, 1
	_, _, _, _, _, _, _, _ = a, b, c, d, n, m, k, l
}

func genericFunctionValue() {
	var f func(int) int
	f, n := identity, 1
	_, _ = f, n
}

func unresolvedParts() {
	var m unresolvedAlias
	m, err := unresolved()
	var i interface{ unresolvedInterface }
	i, err2 := anyValue()
	_, _, _, _ = m, err, i, err2
}
