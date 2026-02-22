// Copyright 2026 apstndb
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/apstndb/go-filedeps/filedeps"
	"github.com/apstndb/go-filedeps/output"
)

func main() {
	format := flag.String("f", "text", "Output format: text, json, dot")
	flag.StringVar(format, "format", "text", "Output format: text, json, dot")
	includeTests := flag.Bool("include-test", false, "Include _test.go files")
	focus := flag.String("focus", "", "Show only deps of a specific file")
	symbolDetail := flag.Bool("symbol-detail", false, "Show qualified symbol names (Type.Method)")
	cluster := flag.Bool("cluster", false, "Suggest file clusters")
	dir := flag.String("C", "", "Change to directory before loading (for cross-module analysis)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: go-filedeps [flags] <package-path>\n\n")
		fmt.Fprintf(os.Stderr, "Analyze intra-package file-level dependencies in a Go package.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	pattern := flag.Arg(0)

	// If the pattern looks like a filesystem path (starts with . or /),
	// resolve it to set the working directory for package loading.
	workDir := *dir
	if workDir == "" && (strings.HasPrefix(pattern, ".") || strings.HasPrefix(pattern, "/")) {
		absPath, err := filepath.Abs(pattern)
		if err == nil {
			if info, err := os.Stat(absPath); err == nil && info.IsDir() {
				workDir = absPath
				pattern = "."
			}
		}
	}

	opts := filedeps.Options{
		Dir:           workDir,
		IncludeTests:  *includeTests,
		FocusFile:     *focus,
		SymbolDetail:  *symbolDetail,
		BuildClusters: *cluster,
	}

	graph, err := filedeps.Analyze(pattern, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if *cluster {
		clusters := filedeps.BuildClusters(graph)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(clusters); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	var writeErr error
	switch *format {
	case "text":
		writeErr = output.Text(os.Stdout, graph)
	case "json":
		writeErr = output.JSON(os.Stdout, graph)
	case "dot":
		writeErr = output.Dot(os.Stdout, graph)
	default:
		fmt.Fprintf(os.Stderr, "Unknown format: %s\n", *format)
		os.Exit(1)
	}

	if writeErr != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", writeErr)
		os.Exit(1)
	}
}