package simple_fuzzy_string_matcher

import (
	"math"
	"sort"
)

// Match represents a single candidate string and its similarity score.
type Match struct {
	// Value is the candidate string.
	Value string
	// Score is the normalized similarity in [0, 1], where 1 means identical.
	Score float64
}

// LevenshteinDistance returns the edit distance between a and b.
//
// The distance is the minimum number of single-character insertions,
// deletions, or substitutions required to turn a into b. It is symmetric.
// The implementation uses two rolling rows of the dynamic-programming table,
// which keeps memory at O(min(len(a), len(b))) while remaining O(len(a)*len(b))
// in time. Characters are compared as runes so that multi-byte input is handled
// correctly.
func LevenshteinDistance(a, b string) int {
	ar := []rune(a)
	br := []rune(b)

	// Work on the shorter string as the column dimension to minimize memory.
	if len(ar) < len(br) {
		ar, br = br, ar
	}

	if len(br) == 0 {
		return len(ar)
	}

	prev := make([]int, len(br)+1)
	curr := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(ar); i++ {
		curr[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			deletion := prev[j] + 1
			insertion := curr[j-1] + 1
			substitution := prev[j-1] + cost
			curr[j] = min3(deletion, insertion, substitution)
		}
		prev, curr = curr, prev
	}

	return prev[len(br)]
}

// Similarity converts an edit distance into a normalized score in [0, 1].
//
// The score is 1 - distance/max(len(a), len(b)). Two empty strings are
// considered identical (score 1). If one string is empty and the other is not,
// the score is 0. This normalization is chosen because it is bounded, symmetric,
// and gives a natural meaning to the threshold: a score of 0.8 means "at most
// 20% of the characters need to change".
func Similarity(a, b string) float64 {
	la := len([]rune(a))
	lb := len([]rune(b))
	maxLen := la
	if lb > maxLen {
		maxLen = lb
	}
	if maxLen == 0 {
		return 1
	}
	d := LevenshteinDistance(a, b)
	return 1 - float64(d)/float64(maxLen)
}

// Find returns the candidates whose similarity to query is at least threshold.
//
// The result is sorted by descending score; ties are broken by the order in
// which the candidates appeared in the input, so the output is deterministic.
// A threshold of 0 returns every candidate (including empty strings); a
// threshold of 1 returns only exact matches. The threshold is clamped to [0, 1].
// Candidates are compared as-is; no case folding or trimming is applied, because
// callers usually want to control that themselves.
func Find(query string, candidates []string, threshold float64) []Match {
	if threshold < 0 {
		threshold = 0
	}
	if threshold > 1 {
		threshold = 1
	}

	matches := make([]Match, 0, len(candidates))
	for _, c := range candidates {
		s := Similarity(query, c)
		if s >= threshold {
			matches = append(matches, Match{Value: c, Score: s})
		}
	}

	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].Score > matches[j].Score
	})

	return matches
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// Score is a convenience wrapper around Similarity for a single pair.
// It exists so that callers who only need the number do not have to import
// math themselves when comparing with a tolerance.
func Score(a, b string) float64 {
	return Similarity(a, b)
}

// EqualWithin reports whether two similarity scores are equal within eps.
//
// Floating point comparison with == is unreliable for derived values, so this
// helper is exported for callers who want the same tolerance the tests use.
func EqualWithin(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}
