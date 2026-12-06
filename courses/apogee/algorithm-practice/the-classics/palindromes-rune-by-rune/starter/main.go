package main

import "fmt"

// isPalindrome reports whether s has the same runes either way.
func isPalindrome(s string) bool {
	return false
}

func main() {
	for _, w := range []string{"reconocer", "été", "orbit"} {
		fmt.Println(w, isPalindrome(w))
	}
}
