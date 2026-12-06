package main

import "fmt"

// nextPass finds the first of n passes with an AOS at or after t.
func nextPass(n int, aos func(int) int, t int) int {
	for i := 0; i < n; i++ {
		if aos(i) >= t {
			return i
		}
	}
	return n
}

func main() {
	times := []int{60, 146, 232, 318, 404}
	aos := func(i int) int { return times[i] }
	fmt.Println(nextPass(len(times), aos, 200))
}
