// Copyright 2026 apstndb
package filedeps_test

import (
	"sort"
	"testing"

	"github.com/apstndb/go-filedeps/filedeps"
)

func TestAnalyze_Simple(t *testing.T) {
	g, err := filedeps.Analyze("github.com/apstndb/go-filedeps/testdata/simple", filedeps.Options{})
	if err != nil {
		t.Fatal(err)
	}

	if len(g.Files) != 3 {
		t.Errorf("expected 3 files, got %d", len(g.Files))
	}

	// a.go → b.go (Bfunc), b.go → c.go (Cval)
	edges := edgeMap(g)
	assertEdge(t, edges, "a.go", "b.go", "Bfunc")
	assertEdge(t, edges, "b.go", "c.go", "Cval")

	if len(g.Edges) != 2 {
		t.Errorf("expected 2 edges, got %d", len(g.Edges))
	}
}

func TestAnalyze_Circular(t *testing.T) {
	g, err := filedeps.Analyze("github.com/apstndb/go-filedeps/testdata/circular", filedeps.Options{})
	if err != nil {
		t.Fatal(err)
	}

	edges := edgeMap(g)
	assertEdge(t, edges, "x.go", "y.go", "Yval")
	assertEdge(t, edges, "y.go", "x.go", "Xval")

	if len(g.Edges) != 2 {
		t.Errorf("expected 2 edges, got %d", len(g.Edges))
	}
}

func TestAnalyze_Hub(t *testing.T) {
	g, err := filedeps.Analyze("github.com/apstndb/go-filedeps/testdata/hub", filedeps.Options{})
	if err != nil {
		t.Fatal(err)
	}

	// hub.go should be depended on by at least 5 clients.
	var hubFile filedeps.FileInfo
	for _, fi := range g.Files {
		if fi.Name == "hub.go" {
			hubFile = fi
			break
		}
	}

	if len(hubFile.DependedBy) < 5 {
		t.Errorf("hub.go expected >=5 dependedBy, got %d: %v", len(hubFile.DependedBy), hubFile.DependedBy)
	}
}

func TestAnalyze_Focus(t *testing.T) {
	g, err := filedeps.Analyze("github.com/apstndb/go-filedeps/testdata/simple", filedeps.Options{
		FocusFile: "b.go",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Focus on b.go: should include a.go (depends on b), b.go, c.go (b depends on c)
	names := fileNames(g)
	for _, expected := range []string{"a.go", "b.go", "c.go"} {
		if !contains(names, expected) {
			t.Errorf("expected %s in focused files, got %v", expected, names)
		}
	}
}

func TestAnalyze_SymbolDetail(t *testing.T) {
	g, err := filedeps.Analyze("github.com/apstndb/go-filedeps/testdata/hub", filedeps.Options{
		SymbolDetail: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// With symbol detail, Config type references should appear.
	found := false
	for _, e := range g.Edges {
		for _, s := range e.Symbols {
			if s == "Config" || s == "DefaultConfig" || s == "Helper" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("expected to find symbol names in edges with --symbol-detail")
	}
}

func TestBuildClusters_Hub(t *testing.T) {
	g, err := filedeps.Analyze("github.com/apstndb/go-filedeps/testdata/hub", filedeps.Options{})
	if err != nil {
		t.Fatal(err)
	}

	clusters := filedeps.BuildClusters(g)
	if len(clusters) == 0 {
		t.Fatal("expected at least one cluster")
	}

	// The largest cluster should contain hub.go.
	largest := clusters[0]
	if !contains(largest.Files, "hub.go") {
		t.Errorf("expected hub.go in largest cluster, got %v", largest.Files)
	}
}

// --- helpers ---

type edgeKey struct{ from, to string }

func edgeMap(g *filedeps.Graph) map[edgeKey][]string {
	m := make(map[edgeKey][]string)
	for _, e := range g.Edges {
		m[edgeKey{e.From, e.To}] = e.Symbols
	}
	return m
}

func assertEdge(t *testing.T, edges map[edgeKey][]string, from, to, symbol string) {
	t.Helper()
	syms, ok := edges[edgeKey{from, to}]
	if !ok {
		t.Errorf("expected edge %s → %s, not found", from, to)
		return
	}
	if !contains(syms, symbol) {
		t.Errorf("expected symbol %q in edge %s → %s, got %v", symbol, from, to, syms)
	}
}

func fileNames(g *filedeps.Graph) []string {
	names := make([]string, len(g.Files))
	for i, f := range g.Files {
		names[i] = f.Name
	}
	sort.Strings(names)
	return names
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}