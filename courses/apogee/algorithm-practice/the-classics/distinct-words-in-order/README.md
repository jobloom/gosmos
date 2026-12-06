---
slug: distinct-words-in-order
title: Distinct Words in Order
type: code_tests
position: 6
difficulty: 4
topics: maps, slices, strings
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:12:04Z
---
Yusra brings the next problem from her inbox, where Hollis's subject lines arrive in capitals: "TL;DR: I need each word once, in the order he first used it."

A `map[string]bool` remembers which words you have met, but a `range` over a map visits its keys in no fixed order, so the map can't tell you which came first. Keep the order in a slice, and use the map only to ask "met it before?":

```go
met := map[string]bool{"yst": true}
if !met["cwr"] {
	fmt.Println("first time: cwr")
}
```

## Your task

Complete `distinctWords` so it returns each word of `s` once, lowercased with `strings.ToLower`, in the order of its first appearance. Punctuation stays part of a word.
