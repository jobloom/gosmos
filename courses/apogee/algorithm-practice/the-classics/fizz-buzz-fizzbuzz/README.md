---
slug: fizz-buzz-fizzbuzz
title: Fizz, Buzz, FizzBuzz
type: code
position: 0
difficulty: 2
topics: conditionals, loops, switch
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:12:04Z
---
Monday morning at the backend desks. Nkem's practice set opens where most practice sets do, with FizzBuzz, and you solve it before any new engineer meets it.

The `%` operator gives the remainder of a division, so `n%3 == 0` means 3 divides `n`. A `switch` with no value runs only its first true case, so a case that overlaps the others has to come first:

```go
switch {
case n%2 == 0:
	fmt.Println(n, "is even")
default:
	fmt.Println(n, "is odd")
}
```

## Your task

Change the loop to print `Fizz` for multiples of 3, `Buzz` for multiples of 5, `FizzBuzz` for multiples of both, and the number for the rest.
