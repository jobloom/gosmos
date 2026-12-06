---
slug: greatest-common-divisor
title: The Greatest Common Divisor
type: code_tests
position: 1
difficulty: 4
topics: functions, loops
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T10:31:50Z
---
Tomás brings a problem from the oldest page of his notebook: the greatest common divisor, the largest number that divides two others. "Euclid wrote it down more than two thousand years ago, and it still needs nothing but remainders!"

Euclid's algorithm rests on one rule: the greatest common divisor of `a` and `b` is the same as that of `b` and `a%b`. Each step makes the numbers smaller, and when the second one reaches 0, the first is the answer. A loop that runs while its condition holds looks like this:

```go
n := 100
for n%2 == 0 {
	n /= 2
}
fmt.Println(n) // 25
```

## Your task

Complete `gcd` so it returns the greatest common divisor of `a` and `b`, which are never negative. `gcd(n, 0)` is `n`, and `gcd(0, 0)` is 0.
