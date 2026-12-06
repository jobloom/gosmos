Count first: a `map[string]int` with one entry per lowercased word from `strings.Fields`, and `counts[w]++` for each.

Copy the map's keys into a slice and sort it with `slices.SortFunc`. Compare the counts first, the larger first; only when they are equal, compare the words with `cmp.Compare`.

Keep at most `k` words: slicing to `min(k, len(words))` never runs past the end.
