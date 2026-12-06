---
slug: fibonacci-up-to-93
title: Fibonacci Up to 93
type: code_tests
position: 2
difficulty: 3
topics: errors, loops, multiple-returns, types
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:12:04Z
---
Tomás made sure his favorite from the battered notebook is in the set: Fibonacci numbers, 0 and 1 and then each the sum of the two before it. "They grow like gossip in the Fishbowl!"

A `uint64` holds whole numbers up to 18,446,744,073,709,551,615. Go doesn't stop a sum that passes it: the result wraps around to a small, wrong number, with no error. F(93) is the last Fibonacci number that fits, so check `n` before adding anything:

```go
var b uint8 = 250
b += 10
fmt.Println(b) // 4: past 255, it wraps
```

## Your task

Complete `fibonacci` so it returns F(n), counting F(0) = 0 and F(1) = 1, for `n` from 0 to 93. For any other `n`, return 0 and an error.
