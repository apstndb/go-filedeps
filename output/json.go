// Copyright 2026 apstndb
package output

import (
	"encoding/json"
	"io"

	"github.com/apstndb/go-filedeps/filedeps"
)

// JSON writes the full dependency graph as indented JSON.
func JSON(w io.Writer, g *filedeps.Graph) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(g)
}