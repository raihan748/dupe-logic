package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raihan748/dupe-logic/pkg/clone"
)

func TestEndToEnd_DirectoryScan(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "dupe-logic-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// File 1: Service A
	fileA := filepath.Join(tempDir, "service_a.go")
	srcA := `package service

func CalculateTotal(prices []float64, tax float64) float64 {
	sum := 0.0
	for _, p := range prices {
		sum += p
	}
	return sum * (1.0 + tax)
}

func DistinctUtility(msg string) string {
	return "prefix: " + msg
}
`
	if err := os.WriteFile(fileA, []byte(srcA), 0644); err != nil {
		t.Fatalf("write fileA: %v", err)
	}

	// File 2: Service B (Contains Type-2 clone of CalculateTotal)
	fileB := filepath.Join(tempDir, "service_b.go")
	srcB := `package service

func ComputeFinalPrice(costs []float64, rate float64) float64 {
	total := 0.0
	for _, c := range costs {
		total += c
	}
	return total * (1.0 + rate)
}

func OtherFunction() int {
	x := 100
	return x * 5
}
`
	if err := os.WriteFile(fileB, []byte(srcB), 0644); err != nil {
		t.Fatalf("write fileB: %v", err)
	}

	opts := clone.DefaultOptions()
	opts.Path = tempDir
	opts.MinLines = 3
	opts.MinNodes = 10

	blocks, _, err := clone.ParseDirectory(opts)
	if err != nil {
		t.Fatalf("ParseDirectory failed: %v", err)
	}

	if len(blocks) < 2 {
		t.Fatalf("expected at least 2 candidate blocks, got %d", len(blocks))
	}

	detector := clone.NewDetector(opts)
	pairs, err := detector.Detect(blocks)
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}

	if len(pairs) != 1 {
		t.Fatalf("expected 1 clone pair between service_a and service_b, got %d", len(pairs))
	}

	pair := pairs[0]
	if pair.Type != clone.Type2 {
		t.Errorf("expected Type2 clone, got %s", pair.Type)
	}
	if pair.Similarity != 1.0 {
		t.Errorf("expected 1.0 similarity, got %f", pair.Similarity)
	}
}
