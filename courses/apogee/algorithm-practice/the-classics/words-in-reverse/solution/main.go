package main

import (
	"fmt"
	"strings"
)

// reverseWords returns the words of s in reverse order.
func reverseWords(s string) string {
	words := strings.Fields(s)
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return strings.Join(words, " ")
}

func main() {
	fmt.Println(reverseWords("Wind 64 gusts 81"))
}
