---
slug: fizzbuzz-from-a-list
title: FizzBuzz From a List
type: code_tests
position: 1
difficulty: 3
topics: functions, loops, slices, strings, structs
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:12:04Z
---
Nkem adds a third rule to FizzBuzz: 7 says `Bazz`. With a case for every combination, three rules need seven cases, and a fourth would need fifteen.

Keep the rules as data instead, a slice of divisors and words, and build the label up: every rule that divides the number adds its word. `FizzBuzz` is then `Fizz` followed by `Buzz`, and no case of its own. Adding to a string looks like this:

```go
code := "PE"
code += "L"
fmt.Println(code) // PEL
```

## Your task

Complete `label` so it joins the words of every rule in `rules` that divides `n`, in the list's order, and returns `n` as text only when none does.
