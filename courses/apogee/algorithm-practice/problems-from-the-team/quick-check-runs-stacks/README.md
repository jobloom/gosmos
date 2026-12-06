---
slug: quick-check-runs-stacks
title: Quick Check: Runs and Stacks
type: quiz
position: 4
difficulty: 4
topics: runes, slices, strings
created: 2026-12-06T10:31:50Z
modified: 2026-12-06T11:01:29Z
---
Before lunch on Tuesday, Nkem checks Sunniva's and Mirela's problems with three questions. The first two are about your `encode`; the last is about this stack, walked over `(()`:

```go
stack := []rune{}
for _, r := range "(()" {
	if r == '(' {
		stack = append(stack, r)
	} else {
		stack = stack[:len(stack)-1]
	}
}
```

## Your task

Pick one answer for each question, then press **Submit**. A wrong pick shows you the right one, and why.
