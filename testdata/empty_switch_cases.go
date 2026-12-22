package fixtures

func emptySwitchCases(a int, v any, ch chan int, err error) {
	// MATCH:6 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch a {
	case 1:
	case 2:
		foo()
	default:
		return
	}

	// a run of empty cases is reported once,
	// on its first case
	// MATCH:17 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch a {
	case 1:
	case 2:
	case 3:
		foo()
	}

	// an empty case followed by default: OK (deliberate "ignore" idiom)
	switch a {
	case 1:
		foo()
	case 2:
	default:
		bar()
	}

	// the issue example also reported by identical-switch-branches: OK here
	switch a {
	case 1:
	case 2:
	default:
		return
	}

	// an empty case before default, then a case: only the case counts
	// MATCH:43 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch a {
	case 1:
	case 2:
		foo()
	case 3:
	default:
		return
	}

	// type switch: no fallthrough suggestion
	// MATCH:54 /empty case clause does not fall through to the next one; merge the cases (case x, y:), or add a comment if it is intentionally empty/
	switch x := v.(type) {
	case int:
	case string:
		foo(x)
	}

	// nested switch inside a func literal
	// MATCH:65 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	_ = func() {
		switch a {
		case 1:
			switch a + 1 {
			case 2:
			case 3:
				foo()
			}
		}
	}

	// side-effect calls in case expressions
	// MATCH:75 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch f("switch", 2) {
	case f("case1", 1):
	case f("case2", 2):
		foo()
	}

	// merged cases: OK
	switch a {
	case 1, 2:
		foo()
	}

	// merged cases with side-effect calls: OK
	switch a {
	case f("a", 1), f("b", 2):
		foo()
	}

	// fallthrough: OK
	switch a {
	case 1:
		fallthrough
	case 2:
		foo()
	}

	// comment inside the empty case: OK
	switch a {
	case 1:
		// nothing to do for 1
	case 2:
		foo()
	}

	// trailing comment on the empty case: OK
	switch a {
	case 1: // nothing to do
	case 2:
		foo()
	}

	// empty cases with comments (edge cases from the issue): OK
	switch a {
	case 1:
		// another comment
	case 2:
		// a comment
	default:
		return
	}

	// empty cases at the end: OK
	switch a {
	case 1:
		foo()
	case 2:
	case 3:
	}

	// all cases empty: OK
	switch a {
	case 1:
	default:
	}

	// select is not checked
	select {
	case <-ch:
	case v := <-ch:
		foo(v)
	}

	// tagless switch is not checked by default
	switch {
	case err == errNoRows:
	case err != nil:
		return
	}

	// tagless switch with init is not checked by default
	switch b := a * 2; {
	case b > 10:
	case b > 5:
		foo()
	}

	// one comment documents the whole run of empty cases: OK
	switch a {
	case 1:
	case 2:
		// nothing to do for 1 and 2
	case 3:
		foo()
	}

	// a commented case splits the run: only the cases after it are reported
	// MATCH:174 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch a {
	case 1:
		// nothing to do for 1
	case 2:
	case 3:
		foo()
	}

	// an empty default before a case can not be merged with it: OK
	switch a {
	default:
	case 1:
		foo()
	}
}
