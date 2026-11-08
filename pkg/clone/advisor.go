package clone

import (
	"fmt"
	"strings"
)

// GenerateRecommendation analyzes a detected clone pair and produces an actionable
// refactoring suggestion for vibecoders and engineering teams.
func GenerateRecommendation(cloneType CloneType, sim float64, overlap float64, a, b *CodeBlock) string {
	aName := a.Name
	bName := b.Name
	aContent := strings.ToLower(a.SourceSnippet)
	bContent := strings.ToLower(b.SourceSnippet)

	// Check domain heuristics
	isHTTP := (strings.Contains(aContent, "http.") || strings.Contains(bContent, "http.") ||
		strings.Contains(aContent, "w.write") || strings.Contains(bContent, "w.write") ||
		strings.Contains(aContent, "gin.context") || strings.Contains(bContent, "gin.context"))

	isDB := (strings.Contains(aContent, "query") || strings.Contains(bContent, "query") ||
		strings.Contains(aContent, "sql") || strings.Contains(bContent, "sql") ||
		strings.Contains(aContent, "exec") || strings.Contains(bContent, "exec") ||
		strings.Contains(aContent, "rows.next") || strings.Contains(bContent, "rows.next"))

	isValidation := (strings.Contains(aContent, "validate") || strings.Contains(bContent, "validate") ||
		strings.Contains(aContent, "len(") && strings.Contains(aContent, "error"))

	switch cloneType {
	case Type1:
		if isHTTP {
			return fmt.Sprintf("Identical HTTP handler logic between %q and %q. Consolidate into a reusable HTTP middleware or shared controller handler.", aName, bName)
		}
		if isDB {
			return fmt.Sprintf("Identical database access pattern between %q and %q. Extract into a shared repository query helper or transaction wrapper.", aName, bName)
		}
		return fmt.Sprintf("Identical implementation detected (%s vs %s). Consolidate into a single shared utility in a common package to eliminate code duplication.", aName, bName)

	case Type2:
		if isDB {
			return fmt.Sprintf("Syntactic clone in database routine (%s vs %s). Extract into a generic or parameterized query helper with type-safe arguments.", aName, bName)
		}
		if isValidation {
			return fmt.Sprintf("Syntactic clone in validation routines (%s vs %s). Extract into a unified validation struct tag or reusable validator function.", aName, bName)
		}
		return fmt.Sprintf("Syntactic clone with renamed identifiers/literals (%s vs %s). Extract into a parameterized helper function or Go generic function (`[T any]`) with common parameter signatures.", aName, bName)

	case Type3:
		if isHTTP {
			return fmt.Sprintf("Near-miss handler clone (%.1f%% similarity). Extract the common request parsing/validation and response encoding into a base handler closure.", sim*100)
		}
		if isDB {
			return fmt.Sprintf("Near-miss database routine (%.1f%% similarity). Unify transaction lifecycle into a template method, passing query execution as a functional callback.", sim*100)
		}
		return fmt.Sprintf("Structural clone with divergent statements (%.1f%% similarity, %.1f%% token overlap). Extract common workflow into a template function or pipeline, delegating divergent branches via callbacks or strategy interfaces.", sim*100, overlap*100)

	default:
		return "Refactor duplicate logic into a shared helper function."
	}
}
