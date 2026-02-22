# Agent Guide: go-filedeps

This document provides context for AI agents working on this repository.

## Project Purpose

A CLI tool that analyzes intra-package file-level dependencies in Go packages. It maps which files depend on which other files within the same package, and through what symbols.

Primary use case: evaluating restructuring decisions in large Go packages by understanding file coupling.

## Architecture

### Package Structure

- `main.go` — CLI entry point. Flag parsing with stdlib `flag`, filesystem path detection, dispatch to analysis and output.
- `filedeps/` — Core analysis library.
  - `types.go` — Data structures: `Graph`, `Edge`, `FileInfo`, `Options`.
  - `analyze.go` — Package loading via `go/packages`, symbol-to-file mapping via `TypesInfo.Defs/Uses`, edge building.
  - `cluster.go` — Hub-based file clustering heuristic.
  - `analyze_test.go` — Tests using `testdata/` packages.
- `output/` — Output formatters (text, JSON, DOT). Three functions with identical signatures, no interface needed.
- `testdata/` — Test packages with known dependency structures: `simple` (linear), `circular` (mutual), `hub` (many-to-one).

### Core Algorithm (`filedeps/analyze.go`)

1. Load package with `packages.NeedSyntax | NeedTypes | NeedTypesInfo`
2. Build `symbolFile` map: `types.Object` → declaring filename (from `TypesInfo.Defs`)
3. Build edges: for each `TypesInfo.Uses` entry, if the definition is in a different file of the same package, record `from→to` with symbol name
4. Assemble `Graph` with sorted files and edges

### Key Design Decisions

- **`flag` over `cobra`**: Single command with ~6 flags. No subcommands needed.
- **No Formatter interface**: 3 output functions with identical `(io.Writer, *Graph) error` signatures. Switch in main is clearer than an interface for 3 implementations.
- **`filepath.Base` for filenames**: All files are in the same package directory, so base names are unambiguous.
- **`-C` flag + path auto-detection**: Allows analyzing packages in other modules by setting `packages.Config.Dir`.

## Development

```bash
go test ./...     # Run all tests
go build .        # Build CLI
go run . ./testdata/hub/  # Quick manual test
```

### Adding a New Output Format

Add a function `func FormatName(w io.Writer, g *filedeps.Graph) error` in `output/`, then add a case to the switch in `main.go`.

### Test Conventions

Tests use `testdata/` packages with predictable dependency structures. When adding new test cases, create a new `testdata/` subdirectory with Go files that have known cross-file symbol references.

## Constraints

- All content (code, comments, docs) MUST be in English
- Single-package analysis only (multi-package is a future extension)
- No external dependencies beyond `golang.org/x/tools`