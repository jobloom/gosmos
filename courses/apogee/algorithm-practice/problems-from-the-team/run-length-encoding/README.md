---
slug: run-length-encoding
title: Run-Length Encoding
type: code_tests
position: 2
difficulty: 4
topics: loops, runes, strings
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T11:01:29Z
---
Sunniva's problem arrives in as few words as ever: "Backhaul slow. Wind log repeats. Send less." Ystmark logs the wind as one letter a minute, so an hour of calm is sixty `C`s in a row.

Run-length encoding writes each run of the same letter as its length, then the letter: `CCCCWWS` becomes `4C2W1S`. Walk the text once, count while the letter stays the same, and write the run out when it changes. A `strings.Builder` collects the pieces:

```go
var b strings.Builder
b.WriteString("Wind ")
b.WriteString(strconv.Itoa(64))
b.WriteRune('.')
fmt.Println(b.String()) // Wind 64.
```

## Your task

Complete `encode` so it writes each run of the same rune in `s` as its length followed by the rune. Runs can be longer than 9.
