package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/raihan748/dupe-logic/pkg/clone"
)

func TestTextReporter_Render(t *testing.T) {
	bA := &clone.CodeBlock{
		ID:        "file1.go:10:20:funcA",
		FilePath:  "file1.go",
		Name:      "funcA",
		Signature: "func funcA()",
		StartLine: 10,
		EndLine:   20,
		LineCount: 11,
		NodeCount: 25,
	}
	bB := &clone.CodeBlock{
		ID:        "file2.go:30:40:funcB",
		FilePath:  "file2.go",
		Name:      "funcB",
		Signature: "func funcB()",
		StartLine: 30,
		EndLine:   40,
		LineCount: 11,
		NodeCount: 25,
	}

	summary := &ReportSummary{
		TargetDirectory: ".",
		FilesScanned:    2,
		BlocksAnalyzed:  2,
		ClonePairsFound: 1,
		Type2Count:      1,
		DurationMs:      12,
		Pairs: []clone.ClonePair{
			{
				BlockA:         bA,
				BlockB:         bB,
				Type:           clone.Type2,
				Similarity:     1.0,
				SimilarityPct:  "100.0%",
				TokenOverlap:   1.0,
				Recommendation: "Consolidate generic function",
			},
		},
	}

	var buf bytes.Buffer
	rep := NewTextReporter(true)
	err := rep.Render(&buf, summary)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "DUPE-LOGIC") {
		t.Errorf("expected header banner in output")
	}
	if !strings.Contains(output, "TYPE-2") {
		t.Errorf("expected TYPE-2 in output")
	}
	if !strings.Contains(output, "Consolidate generic function") {
		t.Errorf("expected recommendation in output")
	}
}

func TestTextReporter_CleanCodebase(t *testing.T) {
	summary := &ReportSummary{
		TargetDirectory: ".",
		FilesScanned:    5,
		BlocksAnalyzed:  10,
		ClonePairsFound: 0,
		DurationMs:      5,
	}

	var buf bytes.Buffer
	rep := NewTextReporter(false)
	err := rep.Render(&buf, summary)
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Clean codebase") {
		t.Errorf("expected clean codebase message, got: %s", output)
	}
}

func TestJSONReporter_Render(t *testing.T) {
	summary := &ReportSummary{
		TargetDirectory: "src/",
		FilesScanned:    3,
		BlocksAnalyzed:  8,
		ClonePairsFound: 0,
		DurationMs:      15,
	}

	var buf bytes.Buffer
	rep := NewJSONReporter(true)
	err := rep.Render(&buf, summary)
	if err != nil {
		t.Fatalf("json render failed: %v", err)
	}

	var parsed ReportSummary
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("unmarshal json output failed: %v", err)
	}

	if parsed.TargetDirectory != "src/" || parsed.FilesScanned != 3 {
		t.Errorf("unexpected parsed values: %+v", parsed)
	}
}
