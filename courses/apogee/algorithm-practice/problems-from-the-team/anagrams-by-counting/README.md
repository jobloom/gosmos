---
slug: anagrams-by-counting
title: Anagrams by Counting
type: code_tests
position: 0
difficulty: 4
topics: maps, runes, strings
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T10:37:47Z
---
Monday, and Paz's problem opens the team's week: a game for the long nights at Salar Quieto. "Two words are anagrams when the letters of one, shuffled, spell the other: *amor* and *Roma*!"

Count each word's runes in a `map[rune]int`: two words are anagrams when every rune turns up the same number of times in both. Counting, not only noting which runes appear, is what tells `aab` from `abb`. Counting things in a map looks like this:

```go
seen := map[string]int{}
for _, c := range []string{"YST", "PEL", "YST"} {
	seen[c]++
}
fmt.Println(seen["YST"]) // 2
```

## Your task

Complete `isAnagram` so it reports whether `a` and `b` hold the same runes the same number of times, once both are lowercased.
