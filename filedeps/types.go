// Copyright 2026 apstndb
package filedeps

// Graph represents the file-level dependency structure of a single Go package.
type Graph struct {
	PackagePath string     `json:"package"`
	Files       []FileInfo `json:"files"`
	Edges       []Edge     `json:"edges"`
}

// FileInfo describes a single file's role in the dependency graph.
type FileInfo struct {
	Name        string   `json:"name"`
	Declares    []string `json:"declares,omitempty"`
	DependsOn   []string `json:"depends_on,omitempty"`
	DependedBy  []string `json:"depended_by,omitempty"`
	IsTest      bool     `json:"is_test,omitempty"`
}

// Edge represents a dependency from one file to another, with the symbols that cause it.
type Edge struct {
	From    string   `json:"from"`
	To      string   `json:"to"`
	Symbols []string `json:"symbols"`
}

// Options controls the analysis behavior.
type Options struct {
	Dir           string // Working directory for package resolution
	IncludeTests  bool
	FocusFile     string
	SymbolDetail  bool
	BuildClusters bool
}