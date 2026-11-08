package clone

import (
	"testing"
)

func TestTokenLevenshtein(t *testing.T) {
	tests := []struct {
		name     string
		a        []string
		b        []string
		expected int
	}{
		{"identical", []string{"a", "b", "c"}, []string{"a", "b", "c"}, 0},
		{"empty both", []string{}, []string{}, 0},
		{"empty a", []string{}, []string{"x", "y"}, 2},
		{"empty b", []string{"x", "y"}, []string{}, 2},
		{"single substitution", []string{"a", "b", "c"}, []string{"a", "z", "c"}, 1},
		{"single insertion", []string{"a", "c"}, []string{"a", "b", "c"}, 1},
		{"single deletion", []string{"a", "b", "c"}, []string{"a", "c"}, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dist := TokenLevenshtein(tc.a, tc.b)
			if dist != tc.expected {
				t.Errorf("got %d, expected %d", dist, tc.expected)
			}
		})
	}
}

func TestLevenshteinSimilarity(t *testing.T) {
	if sim := LevenshteinSimilarity([]string{"a", "b"}, []string{"a", "b"}); sim != 1.0 {
		t.Errorf("expected 1.0 for identical slices, got %f", sim)
	}

	if sim := LevenshteinSimilarity([]string{}, []string{}); sim != 1.0 {
		t.Errorf("expected 1.0 for two empty slices, got %f", sim)
	}

	if sim := LevenshteinSimilarity([]string{"a"}, []string{}); sim != 0.0 {
		t.Errorf("expected 0.0 for empty comparison, got %f", sim)
	}

	sim := LevenshteinSimilarity([]string{"a", "b", "c", "d"}, []string{"a", "b", "c", "e"})
	expected := 0.75
	if sim != expected {
		t.Errorf("expected %f, got %f", expected, sim)
	}
}

func TestTokenDiceSimilarity(t *testing.T) {
	// Identical
	a := []string{"foo", "bar", "baz"}
	b := []string{"foo", "bar", "baz"}
	if dice := TokenDiceSimilarity(a, b); dice != 1.0 {
		t.Errorf("expected 1.0, got %f", dice)
	}

	// Completely disjoint
	c := []string{"x", "y", "z"}
	if dice := TokenDiceSimilarity(a, c); dice != 0.0 {
		t.Errorf("expected 0.0, got %f", dice)
	}

	// Partial overlap: a has foo, bar, baz (3). d has foo, bar, other (3). Intersection = 2.
	// Dice = 2*2 / (3+3) = 4/6 = 0.666...
	d := []string{"foo", "bar", "other"}
	dice := TokenDiceSimilarity(a, d)
	if dice < 0.66 || dice > 0.67 {
		t.Errorf("expected ~0.666, got %f", dice)
	}
}

func TestCalculateSimilarity(t *testing.T) {
	tokensA := []string{"FUNC", "ID:foo", "{", "IF", "COND", "RETURN", "}"}
	tokensB := []string{"FUNC", "ID:foo", "{", "IF", "COND", "RETURN", "}"}

	sim, overlap := CalculateSimilarity(tokensA, tokensB)
	if sim != 1.0 || overlap != 1.0 {
		t.Errorf("expected 1.0/1.0, got sim=%f overlap=%f", sim, overlap)
	}
}
