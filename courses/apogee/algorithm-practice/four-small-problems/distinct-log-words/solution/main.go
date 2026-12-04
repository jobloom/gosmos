package main

import (
	"fmt"
	"strings"
)

// DistinctWords returns lowercase whitespace-separated words in first-seen order.
func DistinctWords(text string) []string {
	seen := make(map[string]bool)
	var words []string
	for _, raw := range strings.Fields(text) {
		word := strings.ToLower(raw)
		if !seen[word] {
			seen[word] = true
			words = append(words, word)
		}
	}
	return words
}

func main() {
	fmt.Println(DistinctWords("Go go LOG"))
}
