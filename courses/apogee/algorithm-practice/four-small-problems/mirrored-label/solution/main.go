package main

import "fmt"

// IsPalindrome reports whether text has the same rune sequence in either direction.
func IsPalindrome(text string) bool {
	letters := []rune(text)
	for left, right := 0, len(letters)-1; left < right; left, right = left+1, right-1 {
		if letters[left] != letters[right] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(IsPalindrome("été"))
}
