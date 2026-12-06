---
slug: brackets-that-close
title: Brackets That Close
type: code_tests
position: 3
difficulty: 5
topics: runes, slices, switch
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T11:01:29Z
---
Mirela's problem is, of course, about what to refuse: text whose brackets don't close, the first thing any parser of hers turns away. "Your code accepts the text. Now show me the one it refuses."

Use a slice as a stack: append each opening bracket, and on a closing one, take the last opener off the end. It must be the closer's partner, and when the text ends, nothing may be left open. Taking the last element off a slice looks like this:

```go
stack := []string{"PEL", "YST"}
top := stack[len(stack)-1]
stack = stack[:len(stack)-1]
fmt.Println(top, stack) // YST [PEL]
```

## Your task

Complete `balanced` so it reports whether every `(`, `[` and `{` in `s` is closed by its own partner, the newest first, and no closer comes without an opener. Every other rune is ignored.
