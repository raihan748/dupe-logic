package clone

import (
	"strings"
	"testing"
)

func TestGenerateRecommendation(t *testing.T) {
	blockA := &CodeBlock{
		Name:          "RegisterUser",
		SourceSnippet: "func RegisterUser(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }",
	}
	blockB := &CodeBlock{
		Name:          "RegisterOrg",
		SourceSnippet: "func RegisterOrg(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }",
	}

	rec1 := GenerateRecommendation(Type1, 1.0, 1.0, blockA, blockB)
	if !strings.Contains(rec1, "HTTP") && !strings.Contains(rec1, "Identical") {
		t.Errorf("expected HTTP or identical recommendation, got: %s", rec1)
	}

	rec2 := GenerateRecommendation(Type2, 1.0, 1.0, blockA, blockB)
	if !strings.Contains(rec2, "Syntactic clone") {
		t.Errorf("expected syntactic clone recommendation, got: %s", rec2)
	}

	rec3 := GenerateRecommendation(Type3, 0.88, 0.92, blockA, blockB)
	if !strings.Contains(rec3, "handler clone") && !strings.Contains(rec3, "Structural clone") {
		t.Errorf("expected structural/handler recommendation, got: %s", rec3)
	}
}
