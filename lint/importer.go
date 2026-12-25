package lint

import (
	"errors"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/sync/singleflight"
	"golang.org/x/tools/go/packages"
)

// exportImporter turns unsupported export data versions into ordinary import errors.
// A custom lookup resolves canonical paths, so Import is sufficient for go/types.
type exportImporter struct {
	types.Importer
}

func (i exportImporter) Import(path string) (_ *types.Package, err error) {
	defer func() {
		if r := recover(); r != nil {
			// go/importer panics when the compiler that produced the export data
			// uses a newer format. The internal decoder exposes no error type or
			// sentinel for this case, so match its message and return the error.
			if e, ok := r.(error); ok {
				msg := e.Error()
				if strings.Contains(msg, "export data version") && strings.Contains(msg, "greater than maximum supported version") {
					err = e
					return
				}
			}
			panic(r)
		}
	}()
	return i.Importer.Import(path)
}

// moduleExports locates compiled export data for imports of the linted packages.
//
// It uses [packages.Load] in the target module's build environment, including when
// revive is built with -trimpath. Dependencies are loaded lazily in batches and
// cached for a single lint invocation.
type moduleExports struct {
	dir     string
	pkgDirs []string

	batch    sync.Once
	batchErr error
	fallback singleflight.Group
	mu       sync.RWMutex
	exports  map[string]exportResult

	idleMu sync.Mutex
	idle   []*packageImporter
}

// packageImporter keeps the packages it imported, to reuse them for the next linted package.
// It must serve one linted package at a time: go/types in Go 1.27 has a data race
// when concurrent type checks share imported generic instances.
type packageImporter struct {
	types.Importer

	// fset is shared by the linted packages and their imports,
	// so that positions of local and imported objects never collide.
	fset *token.FileSet
}

// acquireImporter returns an importer for the exclusive use of the caller until it is released.
func (m *moduleExports) acquireImporter() *packageImporter {
	m.idleMu.Lock()
	defer m.idleMu.Unlock()
	if last := len(m.idle) - 1; last >= 0 {
		i := m.idle[last]
		m.idle = m.idle[:last]
		return i
	}
	fset := token.NewFileSet()
	return &packageImporter{
		Importer: exportImporter{importer.ForCompiler(fset, "gc", m.lookup)},
		fset:     fset,
	}
}

func (m *moduleExports) releaseImporter(i *packageImporter) {
	m.idleMu.Lock()
	defer m.idleMu.Unlock()
	m.idle = append(m.idle, i)
}

type exportResult struct {
	file string
	err  error
}

// newExportResolvers returns the module export resolver for each linted package.
func newExportResolvers(pkgs [][]string) ([]*moduleExports, error) {
	resolvers := make([]*moduleExports, len(pkgs))
	byDir := map[string]*moduleExports{}
	byModule := map[string]*moduleExports{}
	for n, files := range pkgs {
		if len(files) == 0 {
			continue
		}

		dir, err := filepath.Abs(filepath.Dir(files[0]))
		if err != nil {
			return nil, err
		}

		m, ok := byDir[dir]
		if !ok {
			root := dir
			if modFile, err := retrieveModFile(dir); err == nil {
				root = filepath.Dir(modFile)
			}
			m = byModule[root]
			if m == nil {
				m = &moduleExports{dir: root, exports: map[string]exportResult{}}
				byModule[root] = m
			}
			m.pkgDirs = append(m.pkgDirs, dir)
			byDir[dir] = m
		}
		resolvers[n] = m
	}
	return resolvers, nil
}

// lookup implements [go/importer.Lookup].
func (m *moduleExports) lookup(path string) (io.ReadCloser, error) {
	file, err := m.exportFile(path)
	if err != nil {
		return nil, err
	}
	return os.Open(file) //nolint:gosec // The Go package driver supplies the export file path, which may be a symlink.
}

func (m *moduleExports) exportFile(path string) (string, error) {
	m.batch.Do(func() { m.batchErr = m.loadDirectImports() })
	if res, ok := m.cachedExport(path); ok {
		return res.file, res.err
	}

	// Individual file sets may not form a buildable package. Resolve their
	// imports directly when dependency discovery did not find them.
	result, _, _ := m.fallback.Do(path, func() (any, error) {
		// Another fallback may have finished since the cache check above.
		if res, ok := m.cachedExport(path); ok {
			return res, nil
		}
		res := m.loadExport(path)
		m.mu.Lock()
		m.exports[path] = res
		m.mu.Unlock()
		return res, nil
	})
	res, _ := result.(exportResult)
	return res.file, res.err
}

func (m *moduleExports) cachedExport(path string) (exportResult, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res, ok := m.exports[path]
	return res, ok
}

func (m *moduleExports) loadExport(path string) exportResult {
	pkgs, err := packages.Load(&packages.Config{
		Dir:  m.dir,
		Mode: packages.NeedName | packages.NeedExportFile,
	}, path)
	for _, pkg := range pkgs {
		if pkg.PkgPath != path {
			continue
		}
		res := packageExport(pkg)
		if res.file != "" {
			return res
		}
		err = errors.Join(err, res.err)
	}
	err = errors.Join(err, m.batchErr)
	if err == nil {
		err = errors.New("package could not be loaded")
	}
	return exportResult{err: fmt.Errorf("no export data for %q: %w", path, err)}
}

// packageExport returns a file or the package-specific reason export data is unavailable.
func packageExport(pkg *packages.Package) exportResult {
	if pkg.ExportFile != "" {
		return exportResult{file: pkg.ExportFile}
	}
	var err error
	for _, pkgErr := range pkg.Errors {
		err = errors.Join(err, pkgErr)
	}
	if err != nil {
		err = fmt.Errorf("no export data for %q: %w", pkg.PkgPath, err)
	}
	return exportResult{err: err}
}

// loadDirectImports discovers direct imports, including those from test variants.
// It runs once before callers can read or write the export cache.
func (m *moduleExports) loadDirectImports() error {
	patterns := make([]string, 0, len(m.pkgDirs))
	for _, dir := range m.pkgDirs {
		patterns = append(patterns, m.relativeDir(dir))
	}
	pkgs, err := packages.Load(&packages.Config{
		Dir: m.dir,
		// NeedDeps populates PkgPath on imported packages, including vendored imports.
		Mode:  packages.NeedName | packages.NeedImports | packages.NeedDeps,
		Tests: true,
	}, patterns...)
	if err != nil {
		return fmt.Errorf("discover package dependencies: %w", err)
	}

	var discoveryErr error
	importMap := map[string]string{}
	paths := map[string]struct{}{}
	patterns = nil
	for _, pkg := range pkgs {
		if pkg.Name == "main" && strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}
		for _, pkgErr := range pkg.Errors {
			discoveryErr = errors.Join(discoveryErr, pkgErr)
		}
		for path, imported := range pkg.Imports {
			target := imported.PkgPath
			if target == "" || target == "unsafe" {
				continue
			}
			if path != target {
				importMap[path] = target
			}
			if _, ok := paths[target]; !ok {
				paths[target] = struct{}{}
				patterns = append(patterns, target)
			}
		}
	}
	if discoveryErr != nil {
		discoveryErr = fmt.Errorf("discover package dependencies: %w", discoveryErr)
	}
	if len(patterns) == 0 {
		return discoveryErr
	}
	slices.Sort(patterns)

	pkgs, err = packages.Load(&packages.Config{
		Dir:  m.dir,
		Mode: packages.NeedName | packages.NeedExportFile,
	}, patterns...)
	if err != nil {
		return errors.Join(discoveryErr, fmt.Errorf("load package export data: %w", err))
	}
	for _, pkg := range pkgs {
		if _, ok := paths[pkg.PkgPath]; !ok {
			continue
		}
		res := packageExport(pkg)
		if res.file != "" || (res.err != nil && m.exports[pkg.PkgPath].file == "") {
			m.exports[pkg.PkgPath] = res
		}
	}

	// Vendored packages in GOPATH mode can have a package path different from
	// the import string used in the source.
	for from, to := range importMap {
		if res, ok := m.exports[to]; ok {
			if _, exists := m.exports[from]; !exists {
				m.exports[from] = res
			}
		}
	}
	return discoveryErr
}

func (m *moduleExports) relativeDir(dir string) string {
	rel, err := filepath.Rel(m.dir, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return dir
	}
	if rel == "." {
		return rel
	}
	return "." + string(filepath.Separator) + rel
}
