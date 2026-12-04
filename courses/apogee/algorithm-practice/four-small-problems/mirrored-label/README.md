---
slug: mirrored-label
title: A Mirrored Label
type: code_tests
position: 1
difficulty: 4
topics: functions, loops, runes, strings
created: 2026-12-04T06:48:24Z
modified: 2026-12-04T06:48:24Z
---
Mirela checks training labels that should read the same from either end. One label contains an accented letter; comparing its individual bytes gives the wrong answer.

A Go string stores UTF-8 bytes. Convert it to `[]rune` when a task compares Unicode code points rather than bytes. For example, this counts two runes:

```go
letters := []rune("a界")
fmt.Println(len(letters))
```

## Your task

Implement `IsPalindrome(text)` in `main.go`. Compare runes from the two ends toward the middle. Empty strings and single runes are palindromes. Preserve case, whitespace and punctuation: `"level"` is true and `"Level"` is false. Do not normalize Unicode or remove accents; composed and decomposed spellings remain different rune sequences. Inputs are valid UTF-8.
