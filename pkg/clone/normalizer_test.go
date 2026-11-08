package clone

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestNormalizer_Basic(t *testing.T) {
	src := `package test
func add(x, y int) int {
	res := x + y
	return res
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatalf("failed to parse test source: %v", err)
	}

	fn := f.Decls[0]
	norm := NewNormalizer()
	exact, normalized, count := norm.Normalize(fn)

	if count == 0 {
		t.Fatalf("expected non-zero node count, got %d", count)
	}
	if len(exact) == 0 || len(normalized) == 0 {
		t.Fatalf("expected tokens, got exact=%d norm=%d", len(exact), len(normalized))
	}

	hashExact := HashTokens(exact)
	hashNorm := HashTokens(normalized)
	if hashExact == "" || hashNorm == "" {
		t.Fatalf("expected non-empty hashes")
	}
}

func TestNormalizer_Type2Equivalence(t *testing.T) {
	// Two functions with identical structure but renamed variables and different literals
	srcA := `package test
func calcSum(items []int, bonus int) int {
	total := 0
	for _, it := range items {
		total += it * 2
	}
	return total + bonus
}`

	srcB := `package test
func aggregateScore(records []int, delta int) int {
	score := 0
	for _, rec := range records {
		score += rec * 10
	}
	return score + delta
}`

	fset := token.NewFileSet()
	fA, err := parser.ParseFile(fset, "a.go", srcA, 0)
	if err != nil {
		t.Fatalf("failed to parse A: %v", err)
	}
	fB, err := parser.ParseFile(fset, "b.go", srcB, 0)
	if err != nil {
		t.Fatalf("failed to parse B: %v", err)
	}

	normA := NewNormalizer()
	exactA, normToksA, _ := normA.Normalize(fA.Decls[0])

	normB := NewNormalizer()
	exactB, normToksB, _ := normB.Normalize(fB.Decls[0])

	// Exact hashes should NOT match because identifiers & literals differ
	if HashTokens(exactA) == HashTokens(exactB) {
		t.Errorf("expected exact hashes to differ for renamed functions")
	}

	// Normalized hashes MUST match because AST structure is identical!
	hashNormA := HashTokens(normToksA)
	hashNormB := HashTokens(normToksB)
	if hashNormA != hashNormB {
		t.Errorf("expected normalized hashes to match for Type-2 clone\nNormA: %v\nNormB: %v", normToksA, normToksB)
	}
}
