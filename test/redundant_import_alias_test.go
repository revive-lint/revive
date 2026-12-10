package test_test

import (
	"testing"

	"github.com/mgechev/revive/rule"
)

func TestRedundantImportAlias(t *testing.T) {
	testRule(t, "redundant_import_alias", &rule.RedundantImportAlias{})
}

func TestRedundantImportAliasWithTypes(t *testing.T) {
	testRule(t, "redundant_import_alias_types", &rule.RedundantImportAlias{})
}
