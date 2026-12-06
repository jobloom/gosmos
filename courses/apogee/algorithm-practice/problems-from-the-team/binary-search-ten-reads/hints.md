Keep two positions, `lo` and `hi`, starting at 0 and `n`. The answer is always somewhere from `lo` to `hi`, and it may be `n` itself.

Read the middle pass once. If its AOS is before `t`, the answer is past the middle, so move `lo` one past it; otherwise the middle could be the answer, so move `hi` onto it, not past it.

Stop when `lo` and `hi` meet: that position is the answer. Picking the middle as `lo + (hi-lo)/2` keeps it below `hi`, so the search never reads position `n`.
