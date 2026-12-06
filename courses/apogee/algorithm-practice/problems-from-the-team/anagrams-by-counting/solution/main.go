package main

import (
	"fmt"
	"strings"
)

// isAnagram reports whether a and b are anagrams of each other.
func isAnagram(a, b string) bool {
	counts := map[rune]int{}
	for _, r := range strings.ToLower(a) {
		counts[r]++
	}
	for _, r := range strings.ToLower(b) {
		counts[r]--
	}
	for _, n := range counts {
		if n != 0 {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(isAnagram("amor", "Roma"))
	fmt.Println(isAnagram("aab", "abb"))
}
