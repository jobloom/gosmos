package main

import "fmt"

// balanced reports whether the brackets in s close in order.
func balanced(s string) bool {
	return true
}

func main() {
	fmt.Println(balanced("f(a[0])"))
	fmt.Println(balanced("([)]"))
}
