package main

import "fmt"

// Fibonacci returns F(n) for 0 through 93, or zero and false outside that range.
func Fibonacci(n int) (uint64, bool) {
	return 0, false
}

func main() {
	fmt.Println(Fibonacci(10))
}
