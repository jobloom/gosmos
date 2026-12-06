package main

import (
	"fmt"
	"strconv"
	"strings"
)

// encode writes each run of one rune in s as its length and rune.
func encode(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		j := i
		for j < len(runes) && runes[j] == runes[i] {
			j++
		}
		b.WriteString(strconv.Itoa(j - i))
		b.WriteRune(runes[i])
		i = j
	}
	return b.String()
}

func main() {
	fmt.Println(encode("CCCCWWS"))
}
