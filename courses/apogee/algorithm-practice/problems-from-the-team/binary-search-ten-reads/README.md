---
slug: binary-search-ten-reads
title: Binary Search in Ten Reads
type: code_tests
position: 8
difficulty: 6
topics: functions, loops
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T11:01:29Z
---
Friday. Ingrid's problem is the question the Board answers all day: which pass comes next? "The archive is sorted by AOS, and every read is a trip to disk. A thousand passes, ten reads. Questions after LOS."

Binary search keeps the range of positions where the answer must be, at first all of them, and reads the middle one. If that pass's AOS, the moment it starts, is before the time, the answer is after it; if not, the answer is there or before it. Each read halves the range, and halving 1,000 runs out in 10 steps:

```go
steps, n := 0, 1000
for n > 0 {
	n /= 2
	steps++
}
fmt.Println(steps) // 10
```

## Your task

Replace the scan in `nextPass` with a binary search for the first pass whose AOS, read with `aos(i)`, is at or after `t`, or `n` if none is; two passes can share an AOS. It may read at most 10 passes of 1,000.
