Check the range first, as with Fibonacci: below 1 or above 3999, return `""` and an error.

Walk `numerals` in order. While `year` is at least the entry's `value`, write its `symbol` with a `strings.Builder` and take the value off `year`.

One `if` per entry isn't enough: 2023 takes `M` twice, `X` twice and `I` three times.
