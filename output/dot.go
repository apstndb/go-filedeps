// Copyright 2026 apstndb
package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/apstndb/go-filedeps/filedeps"
)

// Dot writes the dependency graph in Graphviz DOT format.
func Dot(w io.Writer, g *filedeps.Graph) error {
	fmt.Fprintf(w, "digraph %q {\n", g.PackagePath)
	fmt.Fprintln(w, "  rankdir=LR;")
	fmt.Fprintln(w, "  node [shape=box, style=filled, fillcolor=lightyellow];")
	fmt.Fprintln(w)

	// Mark hub nodes.
	for _, fi := range g.Files {
		if len(fi.DependedBy) >= 5 {
			fmt.Fprintf(w, "  %q [fillcolor=lightsalmon];\n", fi.Name)
		}
	}

	// Edges.
	for _, e := range g.Edges {
		label := strings.Join(e.Symbols, "\\n")
		fmt.Fprintf(w, "  %q -> %q [label=%q];\n", e.From, e.To, label)
	}

	fmt.Fprintln(w, "}")
	return nil
}