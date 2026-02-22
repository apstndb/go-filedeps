// Copyright 2026 apstndb
package filedeps

import "sort"

// Cluster represents a group of tightly-coupled files.
type Cluster struct {
	Name  string   `json:"name"`
	Files []string `json:"files"`
	Hub   string   `json:"hub,omitempty"`
}

// BuildClusters identifies groups of tightly-coupled files using a simple
// hub-based heuristic: files that share the same primary dependency (the file
// they depend on most) are grouped together.
func BuildClusters(g *Graph) []Cluster {
	if len(g.Files) == 0 {
		return nil
	}

	// Build edge weight map: from→to→count of symbols.
	edgeWeight := make(map[string]map[string]int)
	for _, e := range g.Edges {
		if edgeWeight[e.From] == nil {
			edgeWeight[e.From] = make(map[string]int)
		}
		edgeWeight[e.From][e.To] = len(e.Symbols)
	}

	// For each file, find its primary dependency (strongest edge).
	primaryDep := make(map[string]string)
	for file, deps := range edgeWeight {
		var bestDep string
		var bestWeight int
		for dep, w := range deps {
			if w > bestWeight || (w == bestWeight && dep < bestDep) {
				bestDep = dep
				bestWeight = w
			}
		}
		if bestDep != "" {
			primaryDep[file] = bestDep
		}
	}

	// Group files by their primary dependency.
	hubMembers := make(map[string][]string)
	clustered := make(map[string]bool)

	for file, hub := range primaryDep {
		hubMembers[hub] = append(hubMembers[hub], file)
		clustered[file] = true
	}

	var clusters []Cluster
	for hub, members := range hubMembers {
		// Include the hub itself in the cluster.
		allFiles := append([]string{hub}, members...)
		sort.Strings(allFiles)
		// Deduplicate.
		allFiles = dedup(allFiles)

		clusters = append(clusters, Cluster{
			Name:  hub, // Use hub filename as cluster name.
			Files: allFiles,
			Hub:   hub,
		})
		clustered[hub] = true
	}

	// Files with no dependencies form singleton clusters.
	for _, fi := range g.Files {
		if !clustered[fi.Name] {
			clusters = append(clusters, Cluster{
				Name:  fi.Name,
				Files: []string{fi.Name},
			})
		}
	}

	sort.Slice(clusters, func(i, j int) bool {
		if len(clusters[i].Files) != len(clusters[j].Files) {
			return len(clusters[i].Files) > len(clusters[j].Files)
		}
		return clusters[i].Name < clusters[j].Name
	})

	return clusters
}

func dedup(sorted []string) []string {
	if len(sorted) <= 1 {
		return sorted
	}
	result := sorted[:1]
	for _, s := range sorted[1:] {
		if s != result[len(result)-1] {
			result = append(result, s)
		}
	}
	return result
}