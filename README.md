# go-filedeps

Intra-package file-level dependency analyzer for Go.

Answers the question: **"Which files in this package depend on which other files, and through what symbols?"**

## Install

```bash
go install github.com/apstndb/go-filedeps@latest
```

Or add as a tool dependency:

```go
// go.mod
tool github.com/apstndb/go-filedeps
```

## Usage

```bash
# Text output (default) — sorted by dependency count, hub detection
go-filedeps ./internal/mycli/

# JSON output — full graph for scripting with jq
go-filedeps -f json ./internal/mycli/

# Graphviz DOT — pipe to dot for visualization
go-filedeps -f dot ./internal/mycli/ | dot -Tsvg > deps.svg

# Focus on a single file's dependencies
go-filedeps --focus session.go ./internal/mycli/

# Show qualified symbol names (Type.Method)
go-filedeps --symbol-detail ./internal/mycli/

# Suggest file clusters based on shared dependencies
go-filedeps --cluster ./internal/mycli/

# Include test files
go-filedeps --include-test ./internal/mycli/

# Analyze a package in another module
go-filedeps -C /path/to/other/module ./internal/pkg/
```

## Flags

| Flag | Description |
|------|-------------|
| `-f`, `--format` | Output format: `text`, `json`, `dot` (default: `text`) |
| `--include-test` | Include `_test.go` files in analysis |
| `--focus` | Show only dependencies of a specific file |
| `--symbol-detail` | Show qualified symbol names (`Type.Method`) |
| `--cluster` | Suggest file clusters (JSON output) |
| `-C` | Set working directory for cross-module analysis |

## How It Works

1. Loads the target package via `golang.org/x/tools/go/packages`
2. Builds a symbol-to-file map from `TypesInfo.Defs`
3. Traces file-to-file edges from `TypesInfo.Uses` — when an identifier used in file A is defined in file B (same package), that's an edge
4. Assembles the graph with per-file dependency lists and per-edge symbol lists

## Output Formats

**Text** — Files sorted by reverse dependency count. Files with 5+ reverse deps are marked `[HUB]`.

**JSON** — Full `Graph` structure with `files` and `edges` arrays. Each edge includes the list of symbols causing the dependency.

**DOT** — Graphviz digraph. Hub nodes are highlighted in salmon. Edge labels show symbol names.

## License

MIT