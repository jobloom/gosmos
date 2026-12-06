---
slug: a-sieve-for-primes
title: A Sieve for Primes
type: code
position: 5
difficulty: 5
topics: loops, slices
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T10:31:50Z
---
Joss, who leads the flight software of Kessick Polytechnic's satellite, sends the problem his first programming course began with: every prime below 100, found without a single division.

The sieve of Eratosthenes finds primes by crossing out. Start at 2, cross out every multiple of it, move on to the next number still standing, and repeat. Whatever is never crossed out is prime. A `[]bool` remembers what is crossed out, and a loop that steps by `n` reaches every multiple:

```go
for m := 0; m < 20; m += 5 {
	fmt.Print(m, " ")
}
// 0 5 10 15
```

## Your task

Replace the `TODO` with loops that cross out the multiples of every number still standing, so the program prints the 25 primes below 100.
