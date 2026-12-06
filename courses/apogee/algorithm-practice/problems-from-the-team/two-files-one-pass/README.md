---
slug: two-files-one-pass
title: Two Files, One Pass
type: code_tests
position: 7
difficulty: 5
topics: maps, multiple-returns, slices
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T10:31:50Z
---
Thursday, and Yusra's problem comes from Furrowlight: "TL;DR: their monthly allowance has 600 MB left, and Hollis wants it used exactly, by two files. Which two?"

This is the classic two-sum problem. Trying every pair takes a loop inside a loop, but one walk is enough if a map remembers where each size was seen: for each file, look up the size that would complete it, `target - size`, among the files before it. The comma-ok form tells a missing key from a stored 0:

```go
where := map[string]int{"YST": 0, "PEL": 1}
if i, ok := where["PEL"]; ok {
	fmt.Println("PEL at", i) // PEL at 1
}
```

## Your task

Complete `twoSum` so it returns the positions `i < j` of two different files whose sizes add up to `target`, and `true`, or `0, 0, false` if no two do. At most one pair adds up.
