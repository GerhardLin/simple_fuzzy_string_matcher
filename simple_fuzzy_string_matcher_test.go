package simple_fuzzy_string_matcher

import (
	"math"
	"reflect"
	"testing"
)

const eps = 1e-9

func TestLevenshteinDistanceExact(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"kitten", "sitting", 3},
		{"flaw", "lawn", 2},
		{"same", "same", 0},
		{"a", "b", 1},
	}
	for _, c := range cases {
		got := LevenshteinDistance(c.a, c.b)
		if got != c.want {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLevenshteinDistanceSymmetric(t *testing.T) {
	pairs := [][2]string{
		{"abc", "xyz"},
		{"kitten", "sitting"},
		{"", "hello"},
		{"a", "ab"},
	}
	for _, p := range pairs {
		if LevenshteinDistance(p[0], p[1]) != LevenshteinDistance(p[1], p[0]) {
			t.Errorf("distance not symmetric for %q and %q", p[0], p[1])
		}
	}
}

func TestLevenshteinDistanceUnicode(t *testing.T) {
	// "héllo" has four ASCII runes and one accented rune; "hello" has five.
	// Comparing runes rather than bytes yields a distance of 1.
	got := LevenshteinDistance("héllo", "hello")
	if got != 1 {
		t.Errorf("LevenshteinDistance(\"héllo\", \"hello\") = %d, want 1", got)
	}
}

func TestSimilarityExact(t *testing.T) {
	if got := Similarity("", ""); math.Abs(got-1) > eps {
		t.Errorf("Similarity(\"\", \"\") = %v, want 1", got)
	}
	if got := Similarity("", "abc"); math.Abs(got-0) > eps {
		t.Errorf("Similarity(\"\", \"abc\") = %v, want 0", got)
	}
	if got := Similarity("abc", "abc"); math.Abs(got-1) > eps {
		t.Errorf("Similarity(\"abc\", \"abc\") = %v, want 1", got)
	}
}

func TestSimilarityPartial(t *testing.T) {
	// "kitten" -> "sitting" needs 3 edits over 7 characters: 1 - 3/7.
	want := 1 - 3.0/7.0
	got := Similarity("kitten", "sitting")
	if math.Abs(got-want) > eps {
		t.Errorf("Similarity(\"kitten\", \"sitting\") = %v, want %v", got, want)
	}
}

func TestFindThresholdZeroReturnsAll(t *testing.T) {
	candidates := []string{"alpha", "beta", "gamma"}
	got := Find("zzz", candidates, 0)
	if len(got) != len(candidates) {
		t.Fatalf("Find with threshold 0 returned %d matches, want %d", len(got), len(candidates))
	}
}

func TestFindFiltersByThreshold(t *testing.T) {
	candidates := []string{"kitten", "sitting", "smitten", "mitten"}
	got := Find("kitten", candidates, 0.5)
	for _, m := range got {
		if m.Score < 0.5 {
			t.Errorf("match %q has score %v below threshold", m.Value, m.Score)
		}
	}
	// "sitting" has similarity 1-3/7 ≈ 0.571, so it must be present.
	found := false
	for _, m := range got {
		if m.Value == "sitting" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected \"sitting\" among matches, got %v", got)
	}
}

func TestFindSortedByDescendingScore(t *testing.T) {
	candidates := []string{"aa", "ab", "bb", "cc"}
	got := Find("aa", candidates, 0)
	for i := 1; i < len(got); i++ {
		if got[i-1].Score < got[i].Score {
			t.Errorf("results not sorted descending: %v then %v", got[i-1], got[i])
		}
	}
}

func TestFindTiesPreserveInputOrder(t *testing.T) {
	// "ab" and "ba" both have distance 1 from "aa"; stable sort must keep
	// the input order rather than swapping them.
	candidates := []string{"ab", "ba"}
	got := Find("aa", candidates, 0)
	if len(got) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(got))
	}
	if got[0].Value != "ab" || got[1].Value != "ba" {
		t.Errorf("tie order changed: got %v", got)
	}
}

func TestFindClampsThreshold(t *testing.T) {
	candidates := []string{"a", "b"}
	if got := Find("a", candidates, -1); len(got) != 2 {
		t.Errorf("threshold -1 should clamp to 0 and return all, got %d", len(got))
	}
	if got := Find("a", candidates, 2); len(got) != 1 || got[0].Value != "a" {
		t.Errorf("threshold 2 should clamp to 1 and return only exact, got %v", got)
	}
}

func TestFindEmptyCandidates(t *testing.T) {
	got := Find("anything", nil, 0)
	if len(got) != 0 {
		t.Errorf("expected no matches for nil candidates, got %v", got)
	}
}

func TestFindEmptyQuery(t *testing.T) {
	candidates := []string{"", "a"}
	got := Find("", candidates, 0)
	if len(got) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(got))
	}
	// Empty query matches empty candidate with score 1, so it sorts first.
	if got[0].Value != "" || math.Abs(got[0].Score-1) > eps {
		t.Errorf("expected empty candidate first with score 1, got %v", got[0])
	}
}

func TestScoreWrapperMatchesSimilarity(t *testing.T) {
	a, b := "hello", "hallo"
	if math.Abs(Score(a, b)-Similarity(a, b)) > eps {
		t.Errorf("Score and Similarity disagree for %q, %q", a, b)
	}
}

func TestEqualWithin(t *testing.T) {
	if !EqualWithin(1.0, 1.0+1e-12, 1e-9) {
		t.Errorf("EqualWithin should accept values within eps")
	}
	if EqualWithin(1.0, 1.1, 1e-9) {
		t.Errorf("EqualWithin should reject values outside eps")
	}
}

func TestFindReturnsConcreteSlice(t *testing.T) {
	// Guard against accidentally returning a nil slice where an empty one is
	// expected: callers may rely on len() and range over the result.
	got := Find("x", []string{}, 0)
	if got == nil {
		t.Errorf("Find returned nil for empty candidate list")
	}
	if !reflect.DeepEqual(got, []Match{}) {
		t.Errorf("expected empty non-nil slice, got %#v", got)
	}
}
