package fixtures

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"time"
)

type simplifyPrintName string

type simplifyPrintAlias = string

type simplifyPrintStringer struct{}

func (simplifyPrintStringer) String() string { return "" }

type simplifyPrintPtrStringer struct{ n int }

func (*simplifyPrintPtrStringer) String() string { return "" }

type simplifyPrintFormatter struct{}

func (simplifyPrintFormatter) String() string { return "" }

func (simplifyPrintFormatter) Format(fmt.State, rune) {}

type simplifyPrintStruct struct{ b []byte }

func simplifyPrintNewline() {
	fmt.Print("\n")              // MATCH /replace fmt.Print("\n") by fmt.Println()/
	fmt.Printf("\n")             // MATCH /replace fmt.Printf("\n") by fmt.Println()/
	fmt.Print("\x0a")            // MATCH /replace fmt.Print("\n") by fmt.Println()/
	fmt.Fprint(os.Stderr, "\n")  // MATCH /replace fmt.Fprint(w, "\n") by fmt.Fprintln(w)/
	fmt.Fprintf(os.Stderr, "\n") // MATCH /replace fmt.Fprintf(w, "\n") by fmt.Fprintln(w)/
	_ = fmt.Sprintf("\n")        // MATCH /replace fmt.Sprintf("\n") by "\n"/
	_ = fmt.Sprint("\n")         // MATCH /replace fmt.Sprint(...) by its argument, it is already a string/

	fmt.Println()
	fmt.Print()
	fmt.Print("\n\n")
	fmt.Print("text\n")
	fmt.Print("text\n\n") // fmt.Println("text\n") is reported by go vet
	fmt.Print("text", "\n")
	fmt.Fprint(os.Stderr)
}

func simplifyPrintString(s string, name simplifyPrintName, alias simplifyPrintAlias) {
	fmt.Printf("%s", s)                 // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%v", s)                 // MATCH /replace fmt.Printf("%v", ...) by fmt.Print(...)/
	fmt.Printf("%s\n", s)               // MATCH /replace fmt.Printf("%s\n", ...) by fmt.Println(...)/
	fmt.Printf("%v\n", s)               // MATCH /replace fmt.Printf("%v\n", ...) by fmt.Println(...)/
	fmt.Printf(`%s`, s)                 // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%s", name)              // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%s", "text")            // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Fprintf(os.Stderr, "%s", s)     // MATCH /replace fmt.Fprintf(w, "%s", ...) by fmt.Fprint(w, ...)/
	fmt.Fprintf(os.Stderr, "%v\n", s)   // MATCH /replace fmt.Fprintf(w, "%v\n", ...) by fmt.Fprintln(w, ...)/
	_ = fmt.Sprint(s)                   // MATCH /replace fmt.Sprint(...) by its argument, it is already a string/
	_ = fmt.Sprintf("%s", s)            // MATCH /replace fmt.Sprintf("%s", ...) by its argument, it is already a string/
	_ = fmt.Sprintf("%v", s)            // MATCH /replace fmt.Sprintf("%v", ...) by its argument, it is already a string/
	_ = fmt.Sprintf("%s", alias)        // MATCH /replace fmt.Sprintf("%s", ...) by its argument, it is already a string/
	_ = fmt.Sprintf("%s", "100%")       // MATCH /replace fmt.Sprintf("%s", ...) by its argument, it is already a string/
	_ = fmt.Sprintf("%s\n", s)          // MATCH /replace fmt.Sprintf("%s\n", ...) by fmt.Sprintln(...)/
	_ = fmt.Sprintf("%s", name)         // MATCH /replace fmt.Sprintf("%s", ...) by fmt.Sprint(...)/
	func() { fmt.Printf("%s", "in") }() // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/

	_ = fmt.Sprint(name)
	_ = fmt.Sprint(s, s)
	fmt.Print(s)
	fmt.Println(s)
}

func simplifyPrintOtherTypes(err error, n int, b []byte, st simplifyPrintStringer, ps *simplifyPrintPtrStringer, t time.Time) {
	fmt.Printf("%s", err)                      // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%s\n", errors.New("text"))     // MATCH /replace fmt.Printf("%s\n", ...) by fmt.Println(...)/
	fmt.Printf("%s", st)                       // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%s", ps)                       // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%s", t)                        // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
	fmt.Printf("%v", n)                        // MATCH /replace fmt.Printf("%v", ...) by fmt.Print(...)/
	fmt.Printf("%v\n", b)                      // MATCH /replace fmt.Printf("%v\n", ...) by fmt.Println(...)/
	fmt.Printf("%v", nil)                      // MATCH /replace fmt.Printf("%v", ...) by fmt.Print(...)/
	fmt.Printf("%v", simplifyPrintFormatter{}) // MATCH /replace fmt.Printf("%v", ...) by fmt.Print(...)/
	_ = fmt.Sprintf("%s", err)                 // MATCH /replace fmt.Sprintf("%s", ...) by fmt.Sprint(...)/
	_ = fmt.Sprintf("%v", n)                   // MATCH /replace fmt.Sprintf("%v", ...) by fmt.Sprint(...)/

	_ = fmt.Sprint(err)
	_ = fmt.Sprint(n)
}

func simplifyPrintDifferentOutput[T ~string, S fmt.Stringer](b []byte, n int, a any, v reflect.Value, t T, s S) {
	fmt.Printf("%s", b)
	fmt.Printf("%s", n)
	fmt.Printf("%s", a)
	fmt.Printf("%s", v)
	fmt.Printf("%s", t)
	fmt.Printf("%s", s)
	fmt.Printf("%s", nil)
	fmt.Printf("%s", []string{"a"})
	fmt.Printf("%s", simplifyPrintStruct{})
	fmt.Printf("%s", simplifyPrintFormatter{})
	fmt.Printf("%s", simplifyPrintPtrStringer{}) // String has a pointer receiver
	fmt.Printf("%s", undefinedSimplifyPrint)
}

func simplifyPrintOtherFormats(s, format string, args []any) {
	const constFormat = "%s"

	fmt.Printf("%5s", s)
	fmt.Printf("%q", s)
	fmt.Printf("%+v", s)
	fmt.Printf("%s\n\n", s)
	fmt.Printf("\n%s", s)
	fmt.Printf("text %s", s)
	fmt.Printf("%s%s", s, s)
	fmt.Printf("%s", s, s)
	fmt.Printf("%s")
	fmt.Printf(format, s)
	fmt.Printf(constFormat, s)
	fmt.Printf("%s", args...)
	fmt.Print(args...)
	_ = fmt.Sprint(args...)
	_ = fmt.Appendf(nil, "%s", s)
	_ = fmt.Errorf("%s", s)
}

func simplifyPrintVet() {
	const directive = "100%d"

	// go vet reports these constants in calls to functions without format
	fmt.Printf("%s", "100%d")
	fmt.Printf("%s", directive)
	fmt.Printf("%s\n", "text\n")
	fmt.Printf("%s", "text\n") // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/
}

func simplifyPrintFormatOnly(s string, alias simplifyPrintAlias) {
	const text, percent = "text", "100%%"

	_ = fmt.Sprintf(s)          // MATCH /replace fmt.Sprintf(...) by its argument, it is already a string/
	_ = fmt.Sprintf(alias)      // MATCH /replace fmt.Sprintf(...) by its argument, it is already a string/
	_ = fmt.Sprintf(text)       // MATCH /replace fmt.Sprintf(...) by its argument, it is already a string/
	_ = fmt.Sprintf(s + "text") // MATCH /replace fmt.Sprintf(...) by its argument, it is already a string/

	_ = fmt.Sprintf("text") // reported by unnecessary-format
	_ = fmt.Sprintf(percent)
	_ = fmt.Sprintf(undefinedSimplifyPrint)
	fmt.Printf(s)
	fmt.Fprintf(os.Stderr, s)
}

func simplifyPrintConcatDisabled(s string) {
	_ = fmt.Sprintf("text %s", s)
	_ = fmt.Sprintf("%s text", s)
}
