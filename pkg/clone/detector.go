package clone

import (
	"fmt"
	"sort"
)

// CloneGroup represents a cluster of mutually duplicated code blocks.
type CloneGroup struct {
	ID             int          `json:"id"`
	Type           CloneType    `json:"type"`
	AvgSimilarity  float64      `json:"avg_similarity"`
	SimilarityPct  string       `json:"similarity_pct"`
	Blocks         []*CodeBlock `json:"blocks"`
	Recommendation string       `json:"recommendation"`
}

// Detector executes structural clone detection across code blocks.
type Detector struct {
	options DetectionOptions
}

// NewDetector constructs a new Detector with provided options.
func NewDetector(opts DetectionOptions) *Detector {
	return &Detector{
		options: opts,
	}
}

// Detect executes pairwise clone analysis across all supplied CodeBlocks.
func (d *Detector) Detect(blocks []*CodeBlock) ([]ClonePair, error) {
	n := len(blocks)
	if n < 2 {
		return nil, nil
	}

	var pairs []ClonePair

	for i := 0; i < n; i++ {
		bA := blocks[i]
		for j := i + 1; j < n; j++ {
			bB := blocks[j]

			// Skip if comparing identical node instance or overlapping positions in the same file
			if bA.FilePath == bB.FilePath {
				if !(bA.EndLine < bB.StartLine || bB.EndLine < bA.StartLine) {
					continue
				}
			}

			pair, isClone := d.compareBlocks(bA, bB)
			if isClone {
				pairs = append(pairs, pair)
			}
		}
	}

	// Sort pairs: Type 1 -> Type 2 -> Type 3, then descending similarity
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Type != pairs[j].Type {
			return typePriority(pairs[i].Type) < typePriority(pairs[j].Type)
		}
		if pairs[i].Similarity != pairs[j].Similarity {
			return pairs[i].Similarity > pairs[j].Similarity
		}
		if pairs[i].BlockA.FilePath != pairs[j].BlockA.FilePath {
			return pairs[i].BlockA.FilePath < pairs[j].BlockA.FilePath
		}
		return pairs[i].BlockA.StartLine < pairs[j].BlockA.StartLine
	})

	return pairs, nil
}

func (d *Detector) compareBlocks(bA, bB *CodeBlock) (ClonePair, bool) {
	// Case 1: Type 1 Exact Clone
	if bA.ExactHash == bB.ExactHash {
		recommendation := GenerateRecommendation(Type1, 1.0, 1.0, bA, bB)
		return ClonePair{
			BlockA:         bA,
			BlockB:         bB,
			Type:           Type1,
			Similarity:     1.0,
			SimilarityPct:  "100.0%",
			TokenOverlap:   1.0,
			Recommendation: recommendation,
		}, true
	}

	// Case 2: Type 2 Syntactic Clone (renamed identifiers / literal variations)
	if bA.NormalizedHash == bB.NormalizedHash {
		recommendation := GenerateRecommendation(Type2, 1.0, 1.0, bA, bB)
		return ClonePair{
			BlockA:         bA,
			BlockB:         bB,
			Type:           Type2,
			Similarity:     1.0,
			SimilarityPct:  "100.0%",
			TokenOverlap:   1.0,
			Recommendation: recommendation,
		}, true
	}

	// Case 3: Type 3 Structural / Near-Miss Clone
	lenA := len(bA.NormalizedTokens)
	lenB := len(bB.NormalizedTokens)
	if lenA == 0 || lenB == 0 {
		return ClonePair{}, false
	}

	minLen := lenA
	maxLen := lenB
	if lenB < minLen {
		minLen = lenB
		maxLen = lenA
	}

	// Quick length ratio filter: if length difference is too vast, cannot exceed threshold
	if float64(minLen)/float64(maxLen) < (d.options.Threshold * 0.70) {
		return ClonePair{}, false
	}

	// Quick token bag dice filter
	dice := TokenDiceSimilarity(bA.NormalizedTokens, bB.NormalizedTokens)
	if dice < (d.options.Threshold * 0.75) {
		return ClonePair{}, false
	}

	// Detailed composite similarity calculation
	sim, overlap := CalculateSimilarity(bA.NormalizedTokens, bB.NormalizedTokens)
	if sim >= d.options.Threshold {
		recommendation := GenerateRecommendation(Type3, sim, overlap, bA, bB)
		return ClonePair{
			BlockA:         bA,
			BlockB:         bB,
			Type:           Type3,
			Similarity:     sim,
			SimilarityPct:  fmt.Sprintf("%.1f%%", sim*100),
			TokenOverlap:   overlap,
			Recommendation: recommendation,
		}, true
	}

	return ClonePair{}, false
}

func typePriority(t CloneType) int {
	switch t {
	case Type1:
		return 1
	case Type2:
		return 2
	case Type3:
		return 3
	default:
		return 4
	}
}

// GroupPairs clusters clone pairs into connected CloneGroups.
func GroupPairs(pairs []ClonePair) []CloneGroup {
	if len(pairs) == 0 {
		return nil
	}

	// Disjoint-set union (DSU) by block ID
	parent := make(map[string]string)
	blockMap := make(map[string]*CodeBlock)

	var find func(string) string
	find = func(x string) string {
		if p, ok := parent[x]; ok && p != x {
			parent[x] = find(p)
			return parent[x]
		}
		return x
	}

	union := func(x, y string) {
		rootX := find(x)
		rootY := find(y)
		if rootX != rootY {
			parent[rootX] = rootY
		}
	}

	for _, p := range pairs {
		idA := p.BlockA.ID
		idB := p.BlockB.ID
		blockMap[idA] = p.BlockA
		blockMap[idB] = p.BlockB

		if _, exists := parent[idA]; !exists {
			parent[idA] = idA
		}
		if _, exists := parent[idB]; !exists {
			parent[idB] = idB
		}

		union(idA, idB)
	}

	clusters := make(map[string][]*CodeBlock)
	for id := range parent {
		root := find(id)
		clusters[root] = append(clusters[root], blockMap[id])
	}

	var groups []CloneGroup
	groupID := 1

	for _, bList := range clusters {
		if len(bList) < 2 {
			continue
		}

		// Find highest severity clone type and average similarity in this cluster
		var totalSim float64
		count := 0
		highestType := Type3

		for _, p := range pairs {
			inClusterA := false
			inClusterB := false
			for _, b := range bList {
				if b.ID == p.BlockA.ID {
					inClusterA = true
				}
				if b.ID == p.BlockB.ID {
					inClusterB = true
				}
			}
			if inClusterA && inClusterB {
				totalSim += p.Similarity
				count++
				if typePriority(p.Type) < typePriority(highestType) {
					highestType = p.Type
				}
			}
		}

		avgSim := 1.0
		if count > 0 {
			avgSim = totalSim / float64(count)
		}

		rec := GenerateRecommendation(highestType, avgSim, avgSim, bList[0], bList[1])

		groups = append(groups, CloneGroup{
			ID:             groupID,
			Type:           highestType,
			AvgSimilarity:  avgSim,
			SimilarityPct:  fmt.Sprintf("%.1f%%", avgSim*100),
			Blocks:         bList,
			Recommendation: rec,
		})
		groupID++
	}

	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Type != groups[j].Type {
			return typePriority(groups[i].Type) < typePriority(groups[j].Type)
		}
		return groups[i].AvgSimilarity > groups[j].AvgSimilarity
	})

	return groups
}
