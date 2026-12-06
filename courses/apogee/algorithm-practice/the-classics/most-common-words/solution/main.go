package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// topWords returns the k most common words of s, lowercased.
func topWords(s string, k int) []string {
	counts := map[string]int{}
	for _, w := range strings.Fields(s) {
		counts[strings.ToLower(w)]++
	}
	var words []string
	for w := range counts {
		words = append(words, w)
	}
	slices.SortFunc(words, func(a, b string) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	return words[:min(k, len(words))]
}

func main() {
	fmt.Println(topWords("late data LATE pass late", 2))
}
