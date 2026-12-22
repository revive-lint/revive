package fixtures

import (
	"fmt"
	"os"
)

type simplifyPrintConcatName string

func simplifyPrintConcat(s string) {
	_ = fmt.Sprintf("text %s", s) // MATCH /replace fmt.Sprintf("text %s", ...) by "text " + .../
	_ = fmt.Sprintf("text %v", s) // MATCH /replace fmt.Sprintf("text %v", ...) by "text " + .../
	_ = fmt.Sprintf("%s text", s) // MATCH /replace fmt.Sprintf("%s text", ...) by ... + " text"/
	_ = fmt.Sprintf("%v text", s) // MATCH /replace fmt.Sprintf("%v text", ...) by ... + " text"/
	_ = fmt.Sprintf("%s%%", s)    // MATCH /replace fmt.Sprintf("%s%%", ...) by ... + "%"/
	_ = fmt.Sprintf("%%%s", s)    // MATCH /replace fmt.Sprintf("%%%s", ...) by "%" + .../
	_ = fmt.Sprintf("%s%%s", s)   // MATCH /replace fmt.Sprintf("%s%%s", ...) by ... + "%s"/
	_ = fmt.Sprintf("\n%s", s)    // MATCH /replace fmt.Sprintf("\n%s", ...) by "\n" + .../
	_ = fmt.Sprintf("%s\n", s)    // MATCH /replace fmt.Sprintf("%s\n", ...) by fmt.Sprintln(...)/
	_ = fmt.Sprintf("%s", s)      // MATCH /replace fmt.Sprintf("%s", ...) by its argument, it is already a string/
}

func simplifyPrintNoConcat(s string, name simplifyPrintConcatName, b []byte, n int, err error) {
	_ = fmt.Sprintf("a %s b", s)
	_ = fmt.Sprintf("%s %s", s, s)
	_ = fmt.Sprintf("%s %s", s)
	_ = fmt.Sprintf("text %%s", s)
	_ = fmt.Sprintf("text %5s", s)
	_ = fmt.Sprintf("text %q", s)
	_ = fmt.Sprintf("text %[1]s", s)
	_ = fmt.Sprintf("text %s", name)
	_ = fmt.Sprintf("text %s", b)
	_ = fmt.Sprintf("text %v", n)
	_ = fmt.Sprintf("text %s", err)
	fmt.Printf("text %s", s)
	fmt.Fprintf(os.Stderr, "%s text", s)
}
