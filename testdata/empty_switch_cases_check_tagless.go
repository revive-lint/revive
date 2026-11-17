package fixtures

func emptySwitchCasesCheckTagless(a int, err error) {
	// MATCH:6 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch {
	case err == errNoRows:
	case err != nil:
		return
	}

	// MATCH:13 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch b := a * 2; {
	case b > 10:
	case b > 5:
		foo()
	}

	// tagged switch is still checked
	// MATCH:21 /empty case clause does not fall through to the next one; merge the cases (case x, y:), end it with "fallthrough", or add a comment if it is intentionally empty/
	switch a {
	case 1:
	case 2:
		foo()
	}

	// comment documents the guard: OK
	switch {
	case err == errNoRows:
		// no rows is fine
	case err != nil:
		return
	}
}
