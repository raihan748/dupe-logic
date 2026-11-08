package clone

import (
	"strings"
	"testing"
)

func TestDetector_Type1Clone(t *testing.T) {
	src1 := `package sample
// Function calculateDiscount computes final price
func calculateDiscount(price float64, rate float64) float64 {
	discount := price * rate
	if discount > 100.0 {
		discount = 100.0
	}
	return price - discount
}`

	src2 := `package sample
/* 
   Duplicated discount function in another file
*/
func calculateDiscount(price float64, rate float64) float64 {
	discount := price * rate
	if discount > 100.0 {
		discount = 100.0
	}
	return price - discount
}`

	opts := DefaultOptions()
	opts.MinLines = 3
	opts.MinNodes = 10

	blocks1, _, err := ParseSource("billing/discount.go", []byte(src1), opts)
	if err != nil {
		t.Fatalf("parse 1 failed: %v", err)
	}
	blocks2, _, err := ParseSource("checkout/promo.go", []byte(src2), opts)
	if err != nil {
		t.Fatalf("parse 2 failed: %v", err)
	}

	allBlocks := append(blocks1, blocks2...)
	detector := NewDetector(opts)
	pairs, err := detector.Detect(allBlocks)
	if err != nil {
		t.Fatalf("detection failed: %v", err)
	}

	if len(pairs) != 1 {
		t.Fatalf("expected exactly 1 clone pair, got %d", len(pairs))
	}

	pair := pairs[0]
	if pair.Type != Type1 {
		t.Errorf("expected Type1 clone, got %s", pair.Type)
	}
	if pair.Similarity != 1.0 {
		t.Errorf("expected 1.0 similarity for Type 1, got %f", pair.Similarity)
	}
}

func TestDetector_Type2Clone(t *testing.T) {
	// Function A: processes inventory items
	srcA := `package inventory

func ProcessItems(items []int, threshold int) []int {
	result := make([]int, 0)
	for _, it := range items {
		if it > threshold {
			result = append(result, it*2)
		}
	}
	return result
}`

	// Function B: vibecoder re-prompted AI in another package for customer scores
	srcB := `package scoring

func FilterScores(scores []int, cutOff int) []int {
	output := make([]int, 0)
	for _, sc := range scores {
		if sc > cutOff {
			output = append(output, sc*2)
		}
	}
	return output
}`

	opts := DefaultOptions()
	opts.MinLines = 3
	opts.MinNodes = 10

	bA, _, err := ParseSource("inventory/items.go", []byte(srcA), opts)
	if err != nil {
		t.Fatalf("parse A: %v", err)
	}
	bB, _, err := ParseSource("scoring/scores.go", []byte(srcB), opts)
	if err != nil {
		t.Fatalf("parse B: %v", err)
	}

	allBlocks := append(bA, bB...)
	detector := NewDetector(opts)
	pairs, err := detector.Detect(allBlocks)
	if err != nil {
		t.Fatalf("detection failed: %v", err)
	}

	if len(pairs) != 1 {
		t.Fatalf("expected 1 Type-2 clone pair, got %d", len(pairs))
	}

	pair := pairs[0]
	if pair.Type != Type2 {
		t.Errorf("expected Type2 clone, got %s", pair.Type)
	}
	if pair.Similarity != 1.0 {
		t.Errorf("expected 1.0 similarity, got %f", pair.Similarity)
	}
	if !strings.Contains(pair.Recommendation, "Syntactic clone") {
		t.Errorf("expected recommendation for Type-2, got %q", pair.Recommendation)
	}
}

func TestDetector_Type3Clone(t *testing.T) {
	// Function A
	srcA := `package handler

func HandleLogin(username, password string) error {
	if len(username) == 0 {
		return ErrInvalidUsername
	}
	if len(password) < 8 {
		return ErrShortPassword
	}
	user, err := FindUser(username)
	if err != nil {
		return err
	}
	return VerifyPassword(user, password)
}`

	// Function B: same structural skeleton with an extra logging statement
	srcB := `package handler

func AuthenticateAdmin(adminName, secretToken string) error {
	if len(adminName) == 0 {
		return ErrInvalidUsername
	}
	if len(secretToken) < 8 {
		return ErrShortPassword
	}
	user, err := FindAdmin(adminName)
	if err != nil {
		LogAuthFailure(adminName, err)
		return err
	}
	return VerifyPassword(user, secretToken)
}`

	opts := DefaultOptions()
	opts.MinLines = 4
	opts.MinNodes = 15
	opts.Threshold = 0.80

	bA, _, err := ParseSource("auth/login.go", []byte(srcA), opts)
	if err != nil {
		t.Fatalf("parse A: %v", err)
	}
	bB, _, err := ParseSource("auth/admin.go", []byte(srcB), opts)
	if err != nil {
		t.Fatalf("parse B: %v", err)
	}

	allBlocks := append(bA, bB...)
	detector := NewDetector(opts)
	pairs, err := detector.Detect(allBlocks)
	if err != nil {
		t.Fatalf("detection failed: %v", err)
	}

	if len(pairs) != 1 {
		t.Fatalf("expected 1 Type-3 clone pair, got %d", len(pairs))
	}

	pair := pairs[0]
	if pair.Type != Type3 {
		t.Errorf("expected Type3 clone, got %s", pair.Type)
	}
	if pair.Similarity < 0.80 {
		t.Errorf("expected >= 0.80 similarity, got %f", pair.Similarity)
	}
}

func TestDetector_DistinctFunctions(t *testing.T) {
	src1 := `package utils

func ReverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}`

	src2 := `package math

func Fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}`

	opts := DefaultOptions()
	b1, _, _ := ParseSource("s1.go", []byte(src1), opts)
	b2, _, _ := ParseSource("s2.go", []byte(src2), opts)

	detector := NewDetector(opts)
	pairs, err := detector.Detect(append(b1, b2...))
	if err != nil {
		t.Fatalf("detect: %v", err)
	}

	if len(pairs) != 0 {
		t.Errorf("expected 0 clone pairs for distinct functions, got %d", len(pairs))
	}
}

func TestGroupPairs(t *testing.T) {
	b1 := &CodeBlock{ID: "f1:1:10:fnA", Name: "fnA"}
	b2 := &CodeBlock{ID: "f2:1:10:fnB", Name: "fnB"}
	b3 := &CodeBlock{ID: "f3:1:10:fnC", Name: "fnC"}

	pairs := []ClonePair{
		{BlockA: b1, BlockB: b2, Type: Type1, Similarity: 1.0},
		{BlockA: b2, BlockB: b3, Type: Type1, Similarity: 1.0},
	}

	groups := GroupPairs(pairs)
	if len(groups) != 1 {
		t.Fatalf("expected 1 clustered group, got %d", len(groups))
	}

	if len(groups[0].Blocks) != 3 {
		t.Errorf("expected 3 blocks in cluster, got %d", len(groups[0].Blocks))
	}
}
