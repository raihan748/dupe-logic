package report

import (
	"encoding/json"
	"io"
)

// JSONReporter outputs the clone detection report in structured JSON format.
type JSONReporter struct {
	Indent bool
}

// NewJSONReporter constructs a new JSONReporter.
func NewJSONReporter(indent bool) *JSONReporter {
	return &JSONReporter{Indent: indent}
}

// Render writes JSON to w.
func (r *JSONReporter) Render(w io.Writer, summary *ReportSummary) error {
	encoder := json.NewEncoder(w)
	if r.Indent {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(summary)
}
