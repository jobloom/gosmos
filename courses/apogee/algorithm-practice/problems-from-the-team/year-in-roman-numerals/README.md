---
slug: year-in-roman-numerals
title: The Year in Roman Numerals
type: code_tests
position: 6
difficulty: 5
topics: errors, loops, strings, structs
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T10:31:50Z
---
Tomás has ordered a brass plaque for the lobby, "Apogee · founded MMXXIII", and wants any year written the same way. "Then the next plaque needs no notebook!"

Roman numerals are written greedily: take the largest value that fits, write its symbols, take the value off, and repeat. The table `numerals` in `main.go` lists the values largest first, the pairs such as `CM` for 900 and `IV` for 4 included, so no case needs special handling. Division tells you how many times a value fits:

```go
seconds := 3725
fmt.Println(seconds/3600, seconds%3600) // 1 125
```

## Your task

Complete `roman` so it writes `year` with the symbols in `numerals`. Roman numerals have no zero and stop at 3999, so for any other year, return `""` and an error.
