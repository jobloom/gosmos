---
slug: fibonacci-without-overflow
title: Fibonacci Without Overflow
type: code_tests
position: 2
difficulty: 4
topics: conditionals, functions, loops, multiple-returns, types
created: 2026-12-04T06:48:24Z
modified: 2026-12-04T06:48:24Z
---
Mirela adds a sequence exercise to the training checks. The small examples work on paper, but a fixed-width integer cannot hold every later value.

Each Fibonacci number is the sum of the previous two. Keep only those two values as the sequence grows. Updating a pair can use simultaneous assignment:

```go
left, right = right, left+right
```

## Your task

Implement `Fibonacci(n)` in `main.go`, returning `(value, ok)` as `(uint64, bool)`. Use `F(0)=0` and `F(1)=1`. Support indices 0 through 93 inclusive; for any other index, return `(0, false)` before calculating. Every supported index returns `ok=true`. Build the result without an overflowing intermediate sum; you do not need a value beyond `F(n)`.
