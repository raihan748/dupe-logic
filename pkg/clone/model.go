package clone

import (
	"fmt"
	"go/ast"
)

// CloneType represents the formal classification of a code clone.
type CloneType string

const (
	// Type1 represents exact identical code copies, ignoring comments and whitespace.
	Type1 CloneType = "Type-1 (Exact)"
	// Type2 represents syntactically identical code with renamed identifiers, types, or literals.
	Type2 CloneType = "Type-2 (Renamed)"
	// Type3 represents structural/semantic clones with statement additions, deletions, or modifications.
	Type3 CloneType = "Type-3 (Structural)"
)

// CodeBlock represents a candidate AST subtree (function, method, or statement block) analyzed for clones.
type CodeBlock struct {
	ID               string   `json:"id"`
	FilePath         string   `json:"file_path"`
	Name             string   `json:"name"`
	Signature        string   `json:"signature"`
	StartLine        int      `json:"start_line"`
	EndLine          int      `json:"end_line"`
	LineCount        int      `json:"line_count"`
	NodeCount        int      `json:"node_count"`
	ExactTokens      []string `json:"-"`
	NormalizedTokens []string `json:"-"`
	ExactHash        string   `json:"exact_hash"`
	NormalizedHash   string   `json:"normalized_hash"`
	SourceSnippet    string   `json:"source_snippet,omitempty"`
	ASTNode          ast.Node `json:"-"`
}

// ClonePair represents a detected duplicate logic pair between two code blocks.
type ClonePair struct {
	BlockA         *CodeBlock `json:"block_a"`
	BlockB         *CodeBlock `json:"block_b"`
	Type           CloneType  `json:"clone_type"`
	Similarity     float64    `json:"similarity"`
	SimilarityPct  string     `json:"similarity_pct"`
	TokenOverlap   float64    `json:"token_overlap"`
	Recommendation string     `json:"recommendation"`
}

// DetectionOptions holds configuration parameters for the clone detection engine.
type DetectionOptions struct {
	Path         string  `json:"path"`
	MinLines     int     `json:"min_lines"`
	MinNodes     int     `json:"min_nodes"`
	Threshold    float64 `json:"threshold"`
	IgnoreTests  bool    `json:"ignore_tests"`
	DetectBlocks bool    `json:"detect_blocks"`
}

// DefaultOptions returns the recommended default options for detection.
func DefaultOptions() DetectionOptions {
	return DetectionOptions{
		Path:         ".",
		MinLines:     4,
		MinNodes:     15,
		Threshold:    0.85,
		IgnoreTests:  false,
		DetectBlocks: false,
	}
}

// String returns a human-readable identifier for a CodeBlock.
func (b *CodeBlock) String() string {
	return fmt.Sprintf("%s:%d-%d (%s)", b.FilePath, b.StartLine, b.EndLine, b.Name)
}
