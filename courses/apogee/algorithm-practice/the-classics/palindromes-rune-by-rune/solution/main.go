package main

import "fmt"

// isPalindrome reports whether s has the same runes either way.
func isPalindrome(s string) bool {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}
	return true
}

func main() {
	for _, w := range []string{"reconocer", "été", "orbit"} {
		fmt.Println(w, isPalindrome(w))
	}
}
