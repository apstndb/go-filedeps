// Copyright 2026 apstndb
package filedeps

import (
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Analyze loads the specified Go package and builds its intra-package
// file-level dependency graph.
func Analyze(pattern string, opts Options) (*Graph, error) {
	cfg := &packages.Config{
		Mode: packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles,
		Dir:   opts.Dir,
		Tests: opts.IncludeTests,
	}

	pkgs, err := packages.Load(cfg, pattern)
	if err != nil {
		return nil, fmt.Errorf("loading package: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages matched pattern %q", pattern)
	}

	// When tests are included, packages.Load may return multiple packages
	// (the main package and its test variant). Use the first one.
	pkg := pkgs[0]

	if len(pkg.Errors) > 0 {
		var msgs []string
		for _, e := range pkg.Errors {
			msgs = append(msgs, e.Error())
		}
		return nil, fmt.Errorf("package errors: %s", strings.Join(msgs, "; "))
	}

	return buildGraph(pkg, opts)
}

func buildGraph(pkg *packages.Package, opts Options) (*Graph, error) {
	fset := pkg.Fset

	// Step 1: Build symbol→file map from Defs.
	// Maps each types.Object to the base filename where it's defined.
	symbolFile := make(map[types.Object]string)
	for ident, obj := range pkg.TypesInfo.Defs {
		if obj == nil {
			continue
		}
		pos := fset.Position(ident.Pos())
		if !pos.IsValid() {
			continue
		}
		base := filepath.Base(pos.Filename)
		if !opts.IncludeTests && strings.HasSuffix(base, "_test.go") {
			continue
		}
		symbolFile[obj] = base
	}

	// Step 2: Build file→file edges from Uses.
	// edgeSymbols[from][to] = set of symbol names
	type edgeKey struct{ from, to string }
	edgeSymbols := make(map[edgeKey]map[string]bool)
	fileSet := make(map[string]bool)

	for ident, obj := range pkg.TypesInfo.Uses {
		if obj == nil {
			continue
		}
		// Only consider objects defined in the same package.
		if obj.Pkg() != pkg.Types {
			continue
		}

		usePos := fset.Position(ident.Pos())
		if !usePos.IsValid() {
			continue
		}
		useFile := filepath.Base(usePos.Filename)

		if !opts.IncludeTests && strings.HasSuffix(useFile, "_test.go") {
			continue
		}

		defFile, ok := symbolFile[obj]
		if !ok {
			// The definition might be via an embedded field or method.
			// Try to find it from the object's position directly.
			defFile = resolveDefFile(fset, obj, opts)
			if defFile == "" {
				continue
			}
		}

		if useFile == defFile {
			continue // same file, not a cross-file dep
		}

		fileSet[useFile] = true
		fileSet[defFile] = true

		key := edgeKey{from: useFile, to: defFile}
		if edgeSymbols[key] == nil {
			edgeSymbols[key] = make(map[string]bool)
		}
		edgeSymbols[key][symbolName(obj, opts.SymbolDetail)] = true
	}

	// Collect all files from the package (not just those with edges).
	for _, f := range pkg.CompiledGoFiles {
		base := filepath.Base(f)
		if !opts.IncludeTests && strings.HasSuffix(base, "_test.go") {
			continue
		}
		fileSet[base] = true
	}

	// Step 3: Build declared symbols per file.
	fileDeclares := make(map[string]map[string]bool)
	for obj, file := range symbolFile {
		if obj.Parent() == pkg.Types.Scope() || isMethod(obj) {
			// Only package-level declarations and methods.
			name := symbolName(obj, opts.SymbolDetail)
			if fileDeclares[file] == nil {
				fileDeclares[file] = make(map[string]bool)
			}
			fileDeclares[file][name] = true
		}
	}

	// Step 4: Assemble edges.
	var edges []Edge
	dependsOn := make(map[string]map[string]bool)
	dependedBy := make(map[string]map[string]bool)

	for key, syms := range edgeSymbols {
		symbols := sortedKeys(syms)
		edges = append(edges, Edge{
			From:    key.from,
			To:      key.to,
			Symbols: symbols,
		})
		if dependsOn[key.from] == nil {
			dependsOn[key.from] = make(map[string]bool)
		}
		dependsOn[key.from][key.to] = true

		if dependedBy[key.to] == nil {
			dependedBy[key.to] = make(map[string]bool)
		}
		dependedBy[key.to][key.from] = true
	}

	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})

	// Step 5: Assemble FileInfo list.
	var files []FileInfo
	for f := range fileSet {
		fi := FileInfo{
			Name:       f,
			Declares:   sortedKeys(fileDeclares[f]),
			DependsOn:  sortedKeys(dependsOn[f]),
			DependedBy: sortedKeys(dependedBy[f]),
			IsTest:     strings.HasSuffix(f, "_test.go"),
		}
		files = append(files, fi)
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Name < files[j].Name
	})

	// Apply focus filter if set.
	if opts.FocusFile != "" {
		files, edges = filterFocus(files, edges, opts.FocusFile)
	}

	return &Graph{
		PackagePath: pkg.PkgPath,
		Files:       files,
		Edges:       edges,
	}, nil
}

func resolveDefFile(fset *token.FileSet, obj types.Object, opts Options) string {
	pos := fset.Position(obj.Pos())
	if !pos.IsValid() {
		return ""
	}
	base := filepath.Base(pos.Filename)
	if !opts.IncludeTests && strings.HasSuffix(base, "_test.go") {
		return ""
	}
	return base
}

func symbolName(obj types.Object, detail bool) string {
	if !detail {
		return obj.Name()
	}
	// For methods, show Type.Method.
	if fn, ok := obj.(*types.Func); ok {
		sig := fn.Signature()
		if recv := sig.Recv(); recv != nil {
			recvType := recv.Type()
			// Strip pointer.
			if ptr, ok := recvType.(*types.Pointer); ok {
				recvType = ptr.Elem()
			}
			if named, ok := recvType.(*types.Named); ok {
				return named.Obj().Name() + "." + obj.Name()
			}
		}
	}
	return obj.Name()
}

func isMethod(obj types.Object) bool {
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	return fn.Signature().Recv() != nil
}

func filterFocus(files []FileInfo, edges []Edge, focus string) ([]FileInfo, []Edge) {
	relevant := map[string]bool{focus: true}

	// Include files that the focus file depends on or is depended by.
	for _, fi := range files {
		if fi.Name == focus {
			for _, dep := range fi.DependsOn {
				relevant[dep] = true
			}
			for _, dep := range fi.DependedBy {
				relevant[dep] = true
			}
			break
		}
	}

	var filteredFiles []FileInfo
	for _, fi := range files {
		if relevant[fi.Name] {
			filteredFiles = append(filteredFiles, fi)
		}
	}

	var filteredEdges []Edge
	for _, e := range edges {
		if relevant[e.From] && relevant[e.To] {
			filteredEdges = append(filteredEdges, e)
		}
	}

	return filteredFiles, filteredEdges
}

func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}