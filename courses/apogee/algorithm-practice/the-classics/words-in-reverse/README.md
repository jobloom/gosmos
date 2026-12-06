---
slug: words-in-reverse
title: Words in Reverse
type: code_tests
position: 5
difficulty: 3
topics: slices, strings
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:54:33Z
---
Nkem put this problem right after Paz's on purpose: the same walk from both ends, on words instead of letters, swapping instead of comparing.

`strings.Fields` has already split the text into a slice of words, and `strings.Join` puts them back with one space between. Reversing the slice in place means swapping its two ends, then the next two in, until the swaps meet in the middle. Go swaps two values in one assignment:

```go
first, last := "PEL", "YST"
first, last = last, first
fmt.Println(first, last) // YST PEL
```

## Your task

Replace the `TODO` in `reverseWords` with a loop that reverses the order of `words`.
