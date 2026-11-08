package clone

import (
	"math"
)

// TokenLevenshtein calculates the Levenshtein edit distance between two token slices.
// It uses an optimized single-row DP table requiring O(min(len(a), len(b))) memory.
func TokenLevenshtein(a, b []string) int {
	la := len(a)
	lb := len(b)

	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Optimize space by ensuring 'b' is the shorter slice
	if la < lb {
		a, b = b, a
		la, lb = lb, la
	}

	dp := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		dp[j] = j
	}

	for i := 1; i <= la; i++ {
		prevDiag := dp[0]
		dp[0] = i
		for j := 1; j <= lb; j++ {
			temp := dp[j]
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			insertion := dp[j] + 1
			deletion := dp[j-1] + 1
			substitution := prevDiag + cost

			minVal := insertion
			if deletion < minVal {
				minVal = deletion
			}
			if substitution < minVal {
				minVal = substitution
			}

			prevDiag = temp
			dp[j] = minVal
		}
	}

	return dp[lb]
}

// LevenshteinSimilarity computes the normalized similarity ratio in range [0.0, 1.0]
// based on token-level edit distance.
func LevenshteinSimilarity(a, b []string) float64 {
	la := len(a)
	lb := len(b)

	if la == 0 && lb == 0 {
		return 1.0
	}
	if la == 0 || lb == 0 {
		return 0.0
	}

	maxLen := la
	if lb > maxLen {
		maxLen = lb
	}

	dist := TokenLevenshtein(a, b)
	sim := 1.0 - (float64(dist) / float64(maxLen))
	if sim < 0.0 {
		return 0.0
	}
	if sim > 1.0 {
		return 1.0
	}
	return sim
}

// TokenDiceSimilarity computes the Sørensen-Dice coefficient between multiset token bags.
// Range is [0.0, 1.0].
func TokenDiceSimilarity(a, b []string) float64 {
	la := len(a)
	lb := len(b)

	if la == 0 && lb == 0 {
		return 1.0
	}
	if la == 0 || lb == 0 {
		return 0.0
	}

	countsA := make(map[string]int, la)
	for _, tok := range a {
		countsA[tok]++
	}

	intersection := 0
	countsB := make(map[string]int, lb)
	for _, tok := range b {
		countsB[tok]++
	}

	for tok, countA := range countsA {
		if countB, ok := countsB[tok]; ok {
			if countA < countB {
				intersection += countA
			} else {
				intersection += countB
			}
		}
	}

	return (2.0 * float64(intersection)) / float64(la+lb)
}

// CalculateSimilarity returns a composite similarity score between two normalized token sequences.
// It combines token sequence alignment (Levenshtein) and multiset overlap (Dice) for accurate
// structural clone scoring.
func CalculateSimilarity(a, b []string) (similarity float64, tokenOverlap float64) {
	dice := TokenDiceSimilarity(a, b)
	lev := LevenshteinSimilarity(a, b)

	// Weighted blend: 75% sequence alignment (order matters), 25% bag overlap
	composite := (0.75 * lev) + (0.25 * dice)

	// Round to 4 decimal places for consistency
	roundedComp := math.Round(composite*10000) / 10000
	roundedDice := math.Round(dice*10000) / 10000

	return roundedComp, roundedDice
}
