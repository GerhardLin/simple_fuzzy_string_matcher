# simple_fuzzy_string_matcher

Find approximate string matches from a list using Levenshtein edit distance and a similarity threshold.

## Usage

```go
package main

import (
	"fmt"

	fsm "simple_fuzzy_string_matcher"
)

func main() {
	candidates := []string{"kitten", "sitting", "smitten", "mitten", "dog"}

	matches := fsm.Find("kitten", candidates, 0.5)
	for _, m := range matches {
		fmt.Printf("%s %.3f\n", m.Value, m.Score)
	}

	fmt.Println(fsm.LevenshteinDistance("kitten", "sitting")) // 3
	fmt.Println(fsm.Similarity("kitten", "sitting"))          // 0.5714285714285714
}
```

The exported surface is:

- `type Match struct { Value string; Score float64 }`
- `func LevenshteinDistance(a, b string) int`
- `func Similarity(a, b string) float64`
- `func Find(query string, candidates []string, threshold float64) []Match`
- `func Score(a, b string) float64`
- `func EqualWithin(a, b, eps float64) bool`

## Why this exists

Searching a list for strings that are *close* to a query is a common need: typo
suggestions, deduplicating near-identical names, or grouping log messages that
differ only in an ID. A plain `==` misses all of that. This library keeps the
core small: one distance function, one normalization, and one filter.

The trade-off is that the distance is computed pairwise and exactly. That is
O(len(query) * len(candidate)) per candidate and O(n) memory in the candidate
count. It is the right choice for lists of hundreds or thousands of strings.
For millions of candidates you want an index (BK-tree, n-gram index), which is
deliberately out of scope here.

## The awkward edge

`Similarity` normalizes by `max(len(a), len(b))` in *runes*, not bytes. That
means the score is bounded in `[0, 1]` and symmetric, but it also means the
threshold is relative to the longer of the two strings. A threshold of `0.5`
against a very long candidate will admit strings that share little with the
query, because the denominator is large. If you need absolute edit budgets,
call `LevenshteinDistance` directly and compare the integer yourself.

Also note that `Find` does not trim or case-fold. `"Hello"` and `"hello"` are
distance 1 apart, not 0. Apply `strings.ToLower` or `strings.TrimSpace` before
calling if that is what you want; keeping the library case-sensitive means the
caller stays in control of locale-sensitive decisions.
