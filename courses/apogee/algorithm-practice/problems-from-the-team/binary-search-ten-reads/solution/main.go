package main

import "fmt"

// nextPass finds the first of n passes with an AOS at or after t.
func nextPass(n int, aos func(int) int, t int) int {
	lo, hi := 0, n
	for lo < hi {
		mid := lo + (hi-lo)/2
		if aos(mid) < t {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func main() {
	times := []int{60, 146, 232, 318, 404}
	aos := func(i int) int { return times[i] }
	fmt.Println(nextPass(len(times), aos, 200))
}
