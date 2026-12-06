package main

import "fmt"

func main() {
	const limit = 100
	// crossed[n] becomes true once n is known not to be prime.
	crossed := make([]bool, limit)
	// TODO: cross out the multiples of each prime.
	var primes []int
	for n := 2; n < limit; n++ {
		if !crossed[n] {
			primes = append(primes, n)
		}
	}
	fmt.Println(primes)
	fmt.Println(len(primes), "primes below", limit)
}
