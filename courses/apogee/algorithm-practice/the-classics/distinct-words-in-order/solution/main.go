package main

import (
	"fmt"
	"strings"
)

// distinctWords lists each word of s once, lowercased, in order.
func distinctWords(s string) []string {
	met := map[string]bool{}
	var words []string
	for _, w := range strings.Fields(s) {
		w = strings.ToLower(w)
		if !met[w] {
			met[w] = true
			words = append(words, w)
		}
	}
	return words
}

func main() {
	fmt.Println(distinctWords("MISSING chunks AGAIN missing"))
}
