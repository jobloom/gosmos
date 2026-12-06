package main

import "fmt"

// fibonacci returns F(n) for n from 0 to 93, or 0 and an error.
func fibonacci(n int) (uint64, error) {
	if n < 0 || n > 93 {
		return 0, fmt.Errorf("fibonacci: %d is not in 0 to 93", n)
	}
	var a, b uint64 = 0, 1
	for range n {
		a, b = b, a+b
	}
	return a, nil
}

func main() {
	for _, n := range []int{10, 93, 94} {
		fmt.Println(fibonacci(n))
	}
}
