// Copyright 2026 apstndb
package output

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/apstndb/go-filedeps/filedeps"
)

// Text writes a human-readable summary of the dependency graph.
// Files are sorted by total dependency count (depended-by first, then depends-on).
func Text(w io.Writer, g *filedeps.Graph) error {
	fmt.Fprintf(w, "Package: %s\n", g.PackagePath)
	fmt.Fprintf(w, "Files: %d, Edges: %d\n\n", len(g.Files), len(g.Edges))

	// Sort files: most depended-by first (hubs), then most depends-on.
	files := make([]filedeps.FileInfo, len(g.Files))
	copy(files, g.Files)
	sort.Slice(files, func(i, j int) bool {
		bi, bj := len(files[i].DependedBy), len(files[j].DependedBy)
		if bi != bj {
			return bi > bj
		}
		di, dj := len(files[i].DependsOn), len(files[j].DependsOn)
		if di != dj {
			return di > dj
		}
		return files[i].Name < files[j].Name
	})

	for _, fi := range files {
		marker := ""
		if len(fi.DependedBy) >= 5 {
			marker = " [HUB]"
		}
		fmt.Fprintf(w, "%-40s  deps: %-3d  rdeps: %-3d%s\n",
			fi.Name, len(fi.DependsOn), len(fi.DependedBy), marker)

		if len(fi.DependsOn) > 0 {
			fmt.Fprintf(w, "  depends on: %s\n", strings.Join(fi.DependsOn, ", "))
		}
		if len(fi.DependedBy) > 0 {
			fmt.Fprintf(w, "  used by:    %s\n", strings.Join(fi.DependedBy, ", "))
		}
		fmt.Fprintln(w)
	}

	// Print edge details.
	if len(g.Edges) > 0 {
		fmt.Fprintln(w, "--- Edges ---")
		for _, e := range g.Edges {
			fmt.Fprintf(w, "  %s → %s  [%s]\n", e.From, e.To, strings.Join(e.Symbols, ", "))
		}
	}

	return nil
}