Start with an empty slice. Visit every number from 1 through n and append exactly one label for each number.

A multiple of 15 is also a multiple of 3 and 5. Put that case first so an earlier branch cannot hide it.

Use `fmt.Sprint(i)` for an ordinary number. A loop that never starts already handles n equal to zero or below.
