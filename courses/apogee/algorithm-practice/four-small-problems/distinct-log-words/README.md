---
slug: distinct-log-words
title: Distinct Log Words
type: code_tests
position: 3
difficulty: 4
topics: functions, loops, maps, slices, strings
created: 2026-12-04T06:48:24Z
modified: 2026-12-04T06:48:24Z
---
Mirela wants a list of the different words in a training log, in the order they first appear. A map can remember a word, but its iteration order cannot produce that list reliably.

Use `strings.Fields` for whitespace and `strings.ToLower` for Unicode lowercase. Punctuation stays part of a word. These calls produce two words and one lowercase spelling:

```go
parts := strings.Fields("One\tTwo")
word := strings.ToLower("CAFÉ")
```

## Your task

Implement `DistinctWords(text)` in `main.go`. Split on Unicode whitespace, lowercase each word with `strings.ToLower`, and return each lowercase spelling once, preserving its first occurrence. Keep punctuation: `"go,"` differs from `"go"`. Do not perform Unicode normalization or full case folding. Empty or whitespace-only input returns an empty slice; nil is accepted.
