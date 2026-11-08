package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/raihan748/dupe-logic/pkg/clone"
)

// TextReporter prints a visually appealing terminal summary with refactoring advice.
type TextReporter struct {
	Verbose bool
}

// NewTextReporter creates a new TextReporter instance.
func NewTextReporter(verbose bool) *TextReporter {
	return &TextReporter{Verbose: verbose}
}

// Render writes human-readable terminal output to w.
func (r *TextReporter) Render(w io.Writer, summary *ReportSummary) error {
	divider := strings.Repeat("═", 78)
	subdivider := strings.Repeat("─", 78)

	fmt.Fprintln(w, divider)
	fmt.Fprintln(w, " 🔍 DUPE-LOGIC — AST-Based Structural Code Clone & Redundant Logic Detector")
	fmt.Fprintln(w, divider)

	fmt.Fprintf(w, " Target Directory : %s\n", summary.TargetDirectory)
	fmt.Fprintf(w, " Files Scanned    : %d\n", summary.FilesScanned)
	fmt.Fprintf(w, " Blocks Analyzed  : %d\n", summary.BlocksAnalyzed)
	fmt.Fprintf(w, " Clones Detected  : %d (Type-1: %d, Type-2: %d, Type-3: %d)\n",
		summary.ClonePairsFound, summary.Type1Count, summary.Type2Count, summary.Type3Count)
	fmt.Fprintf(w, " Analysis Time    : %d ms\n", summary.DurationMs)
	fmt.Fprintln(w, subdivider)

	if summary.ClonePairsFound == 0 {
		fmt.Fprintln(w, "\n ✨ Clean codebase! No structural clone or redundant logic detected.")
		fmt.Fprintln(w, divider)
		return nil
	}

	fmt.Fprintf(w, "\n ⚡ DETECTED CLONE PAIRS (%d total):\n\n", len(summary.Pairs))

	for i, pair := range summary.Pairs {
		badge := formatBadge(pair.Type)

		fmt.Fprintf(w, " [%d] %s  Similarity: %s (Overlap: %.1f%%)\n",
			i+1, badge, pair.SimilarityPct, pair.TokenOverlap*100)
		fmt.Fprintf(w, "     ├── Block A: %s:%d-%d\n", pair.BlockA.FilePath, pair.BlockA.StartLine, pair.BlockA.EndLine)
		fmt.Fprintf(w, "     │   Name   : %s (%s)\n", pair.BlockA.Name, pair.BlockA.Signature)
		fmt.Fprintf(w, "     │   Metrics: %d lines, %d AST nodes\n", pair.BlockA.LineCount, pair.BlockA.NodeCount)
		fmt.Fprintf(w, "     ├── Block B: %s:%d-%d\n", pair.BlockB.FilePath, pair.BlockB.StartLine, pair.BlockB.EndLine)
		fmt.Fprintf(w, "     │   Name   : %s (%s)\n", pair.BlockB.Name, pair.BlockB.Signature)
		fmt.Fprintf(w, "     │   Metrics: %d lines, %d AST nodes\n", pair.BlockB.LineCount, pair.BlockB.NodeCount)
		fmt.Fprintf(w, "     └── 💡 Advice: %s\n\n", pair.Recommendation)

		if r.Verbose && pair.BlockA.SourceSnippet != "" {
			fmt.Fprintln(w, "         --- Block A Preview ---")
			printIndented(w, pair.BlockA.SourceSnippet, "         | ")
			fmt.Fprintln(w, "         --- Block B Preview ---")
			printIndented(w, pair.BlockB.SourceSnippet, "         | ")
			fmt.Fprintln(w)
		}
	}

	fmt.Fprintln(w, divider)
	fmt.Fprintf(w, " Summary: Found %d duplicate logic instances across %d code blocks.\n",
		summary.ClonePairsFound, summary.BlocksAnalyzed)
	fmt.Fprintln(w, divider)

	return nil
}

func formatBadge(t clone.CloneType) string {
	switch t {
	case clone.Type1:
		return "[TYPE-1: EXACT IDENTICAL]"
	case clone.Type2:
		return "[TYPE-2: SYNTACTIC/RENAMED]"
	case clone.Type3:
		return "[TYPE-3: STRUCTURAL/NEAR-MISS]"
	default:
		return "[CLONE]"
	}
}

func printIndented(w io.Writer, s string, prefix string) {
	lines := strings.Split(s, "\n")
	limit := len(lines)
	if limit > 6 {
		limit = 6
	}
	for i := 0; i < limit; i++ {
		fmt.Fprintf(w, "%s%s\n", prefix, lines[i])
	}
	if len(lines) > 6 {
		fmt.Fprintf(w, "%s... (+%d more lines)\n", prefix, len(lines)-6)
	}
}
