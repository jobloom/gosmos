package main

import (
	"fmt"
	"strconv"
)

// Rule gives the word that every multiple of Divisor gets.
type Rule struct {
	Divisor int
	Word    string
}

// label returns the words of the rules dividing n, or n as text.
func label(n int, rules []Rule) string {
	words := ""
	for _, r := range rules {
		if n%r.Divisor == 0 {
			words += r.Word
		}
	}
	if words == "" {
		return strconv.Itoa(n)
	}
	return words
}

func main() {
	rules := []Rule{{3, "Fizz"}, {5, "Buzz"}, {7, "Bazz"}}
	for _, n := range []int{1, 3, 15, 21, 105} {
		fmt.Println(n, label(n, rules))
	}
}
