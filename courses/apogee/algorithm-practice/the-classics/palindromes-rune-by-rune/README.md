---
slug: palindromes-rune-by-rune
title: Palindromes, Rune by Rune
type: code_tests
position: 4
difficulty: 3
topics: loops, runes, strings
created: 2026-12-06T10:12:04Z
modified: 2026-12-06T10:54:01Z
---
A voice memo from Paz at Salar Quieto: "Hola from 3,840 meters! A palindrome reads the same both ways, like *reconocer*. Make the check work for my words too, accents and all!"

A Go string is bytes, and a letter such as `é` or `ñ` takes two of them, so indexing a string goes byte by byte. Convert it to a `[]rune` first, where each of these letters is a single rune.

```go
word := "año"
fmt.Println(len(word))         // 4
fmt.Println(len([]rune(word))) // 3
```

## Your task

Complete `isPalindrome` so it reports whether `s` has the same runes read from either end. Case, spaces and punctuation all count, so `Level` is not a palindrome.
