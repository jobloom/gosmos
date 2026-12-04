---
slug: fizzbuzz-checklist
title: FizzBuzz Checklist
type: code_tests
position: 0
difficulty: 3
topics: conditionals, formatting, functions, loops, slices
created: 2026-12-04T06:48:24Z
modified: 2026-12-04T06:48:24Z
---
Mirela wants a numbered training checklist. Some rows need one label, some need another, and the rows that satisfy both rules need both labels together.

A number can satisfy more than one divisibility rule. Check the combined case before either individual case, then keep each result in its original position. A small remainder check looks like this:

```go
if count%2 == 0 {
    fmt.Println("even")
}
```

## Your task

Implement `FizzBuzz(n)` in `main.go`. Return one string for every number from 1 through `n`: `"FizzBuzz"` for multiples of 15, `"Fizz"` for other multiples of 3, `"Buzz"` for other multiples of 5, and the decimal number otherwise. For `n <= 0`, return an empty slice; nil is also accepted.
