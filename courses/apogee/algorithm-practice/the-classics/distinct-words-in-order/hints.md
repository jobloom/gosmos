Walk the words of `strings.Fields(s)` in order, and lowercase each one before you ask anything about it, so `MISSING` and `missing` are the same word.

Keep a `map[string]bool` of the words you have met and a slice for the result. Append a word only when the map says `false` for it, and mark it `true` as you do.

Return the slice you appended to. Collecting the map's keys at the end loses the order, even when a few runs happen to come out right.
