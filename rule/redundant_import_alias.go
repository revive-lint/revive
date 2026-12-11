package rule

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/mgechev/revive/lint"
)

// RedundantImportAlias warns on import aliases matching the imported package name.
type RedundantImportAlias struct{}

// Apply applies the rule to given file.
func (*RedundantImportAlias) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	aliasedImports := make([]*ast.ImportSpec, 0, len(file.AST.Imports))
	for _, imp := range file.AST.Imports {
		if imp.Name != nil {
			aliasedImports = append(aliasedImports, imp)
		}
	}

	if len(aliasedImports) == 0 {
		return nil
	}

	// The name of an imported package is not always the last element of its
	// import path (math/rand/v2 holds package rand), so prefer the names
	// resolved by type checking and fall back to the import path for the
	// packages it could not resolve.
	importedPackageNames := map[*ast.ImportSpec]string{}
	if err := file.Pkg.TypeCheck(); err == nil {
		if info := file.Pkg.TypesInfo(); info != nil {
			for _, imp := range aliasedImports {
				if pkgName, ok := info.Defs[imp.Name].(*types.PkgName); ok && pkgName.Imported() != nil {
					if name := pkgName.Imported().Name(); name != "" {
						importedPackageNames[imp] = name
					}
				}
			}
		}
	}

	var failures []lint.Failure
	for _, imp := range aliasedImports {
		packageName, resolved := importedPackageNames[imp]
		if !resolved {
			packageName = getImportPackageName(imp)
		}

		if packageName == imp.Name.Name {
			failures = append(failures, lint.Failure{
				Confidence: 1,
				Failure:    fmt.Sprintf("Import alias %q is redundant", imp.Name.Name),
				Node:       imp,
				Category:   lint.FailureCategoryImports,
			})
		}
	}

	return failures
}

// Name returns the rule name.
func (*RedundantImportAlias) Name() string {
	return "redundant-import-alias"
}

func getImportPackageName(imp *ast.ImportSpec) string {
	const pathSep = "/"
	const strDelim = `"`

	path := imp.Path.Value
	i := strings.LastIndex(path, pathSep)
	if i == -1 {
		return strings.Trim(path, strDelim)
	}

	return strings.Trim(path[i+1:], strDelim)
}
