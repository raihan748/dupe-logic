package report

import (
	"io"

	"github.com/raihan748/dupe-logic/pkg/clone"
)

// ReportSummary encapsulates the aggregated results of a clone detection run.
type ReportSummary struct {
	TargetDirectory string             `json:"target_directory"`
	FilesScanned    int                `json:"files_scanned"`
	BlocksAnalyzed  int                `json:"blocks_analyzed"`
	ClonePairsFound int                `json:"clone_pairs_found"`
	Type1Count      int                `json:"type1_count"`
	Type2Count      int                `json:"type2_count"`
	Type3Count      int                `json:"type3_count"`
	DurationMs      int64              `json:"duration_ms"`
	Pairs           []clone.ClonePair  `json:"pairs"`
	Groups          []clone.CloneGroup `json:"groups"`
}

// Reporter specifies the interface for formatting clone detection output.
type Reporter interface {
	Render(w io.Writer, summary *ReportSummary) error
}
