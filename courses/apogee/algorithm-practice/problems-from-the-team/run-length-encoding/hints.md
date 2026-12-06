Turn `s` into a `[]rune` and walk it with an index. From the start of each run, count how many of the same rune follow before a different one, or the end.

When a run ends, write its length with `strconv.Itoa` and then the rune, and start the next run where this one stopped.

Don't lose the last run: it ends where the text does, not where a different rune appears. `CWC` has three runs, so `C` is written twice.
