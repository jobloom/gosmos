package main

import "fmt"

// balanced reports whether the brackets in s close in order.
func balanced(s string) bool {
	partner := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var stack []rune
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			stack = append(stack, r)
		case ')', ']', '}':
			n := len(stack)
			if n == 0 || stack[n-1] != partner[r] {
				return false
			}
			stack = stack[:n-1]
		}
	}
	return len(stack) == 0
}

func main() {
	fmt.Println(balanced("f(a[0])"))
	fmt.Println(balanced("([)]"))
}
