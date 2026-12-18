package lint

import (
	"fmt"
	"go/importer"
	"go/token"
	"io"
	"strings"
	"testing"
)

func TestExportImporter_UnsupportedVersion(t *testing.T) {
	t.Parallel()

	// Construct a minimal Go archive with a unified export data version that
	// no current importer supports. No second toolchain is needed.
	data := "go object test\n$$B\nu\xff\xff\xff\xff\n$$\n"
	archive := fmt.Sprintf("!<arch>\n%-16s%-12d%-6d%-6d%-8d%-10d`\n%s", "__.PKGDEF", 0, 0, 0, 0, len(data), data)
	lookup := func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(archive)), nil
	}
	i := exportImporter{importer.ForCompiler(token.NewFileSet(), "gc", lookup)}
	pkg, err := i.Import("example.com/dependency")
	if pkg != nil || err == nil || !strings.Contains(err.Error(), "rebuild revive with a newer Go version") {
		t.Errorf("got package %v, error %v, want an unsupported export version error", pkg, err)
	}
}

func TestExportImporter_UnexpectedPanic(t *testing.T) {
	t.Parallel()

	lookup := func(string) (io.ReadCloser, error) {
		panic("unexpected importer panic")
	}
	i := exportImporter{importer.ForCompiler(token.NewFileSet(), "gc", lookup)}
	defer func() {
		if r := recover(); r != "unexpected importer panic" {
			t.Errorf("got panic %v, want unexpected importer panic", r)
		}
	}()
	_, _ = i.Import("example.com/dependency")
}
