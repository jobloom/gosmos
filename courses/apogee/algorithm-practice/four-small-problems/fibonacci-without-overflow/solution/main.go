package main

import "fmt"

// Fibonacci returns F(n) for 0 through 93, or zero and false outside that range.
func Fibonacci(n int) (uint64, bool) {
	if n < 0 || n > 93 {
		return 0, false
	}
	if n == 0 {
		return 0, true
	}
	var previous, current uint64 = 0, 1
	for i := 1; i < n; i++ {
		previous, current = current, previous+current
	}
	return current, true
}

func main() {
	fmt.Println(Fibonacci(10))
}
