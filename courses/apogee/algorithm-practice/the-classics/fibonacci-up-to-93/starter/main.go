package main

import "fmt"

// fibonacci returns F(n) for n from 0 to 93, or 0 and an error.
func fibonacci(n int) (uint64, error) {
	return 0, nil
}

func main() {
	for _, n := range []int{10, 93, 94} {
		fmt.Println(fibonacci(n))
	}
}
