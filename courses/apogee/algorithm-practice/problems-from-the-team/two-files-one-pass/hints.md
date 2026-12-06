For each file, the size that would complete it is `target - size`. The only question is whether an earlier file had that size.

Keep a `map[int]int` from each size to where it was. Look the complement up first, then record the current file, so a file is never paired with itself.

When the lookup finds a position, that file came earlier: it is `i`, and the file in your hand is `j`.
