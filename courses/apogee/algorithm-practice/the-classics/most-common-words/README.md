---
slug: most-common-words
title: The Most Common Words
type: code_tests
position: 8
difficulty: 5
topics: maps, slices, sorting, strings
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:54:01Z
---
Friday. Yusra's last classic comes from her inbox: "TL;DR: which words do customers use most? The top three, and the same list every time I ask."

Count the words in a `map[string]int`, then copy its keys into a slice and sort that, so the order no longer depends on the map. Sort by count, largest first, and when two counts tie, by the word itself, so every run gives the same list. `slices.SortFunc` sorts with a comparison you write:

```go
modes := []string{"NOMINAL", "SAFE", "DETUMBLE"}
slices.SortFunc(modes, func(a, b string) int {
	return cmp.Compare(len(a), len(b))
})
fmt.Println(modes) // [SAFE NOMINAL DETUMBLE]
```

## Your task

Complete `topWords` so it returns the `k` most common words of `s`, lowercased, most common first, with ties in alphabetical order. Return them all when there are fewer than `k`.
