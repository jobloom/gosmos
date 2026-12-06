package main

import (
	"fmt"
	"strings"
)

// reverseWords returns the words of s in reverse order.
func reverseWords(s string) string {
	words := strings.Fields(s)
	// TODO: reverse the order of words.
	return strings.Join(words, " ")
}

func main() {
	fmt.Println(reverseWords("Wind 64 gusts 81"))
}
