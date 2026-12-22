package fixtures

import (
	format "fmt"
)

type simplifyPrinter struct{}

func (simplifyPrinter) Print(...any) {}

func (simplifyPrinter) Printf(string, ...any) {}

func simplifyPrintImport(s string) {
	format.Print("\n")     // MATCH /replace fmt.Print("\n") by fmt.Println()/
	format.Printf("%s", s) // MATCH /replace fmt.Printf("%s", ...) by fmt.Print(...)/

	fmt := simplifyPrinter{}
	fmt.Print("\n")
	fmt.Printf("%s", s)
}
