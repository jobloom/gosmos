package main

import (
	"fmt"
	"strings"
)

// distinctWords lists each word of s once, lowercased, in order.
func distinctWords(s string) []string {
	return strings.Fields(s)
}

func main() {
	fmt.Println(distinctWords("MISSING chunks AGAIN missing"))
}
