`words` already holds the words in their order; only that order has to change before the `Join`.

Use two indexes, one at each end of `words`, as in the palindrome. Swap the two words they point at, then move both indexes toward the middle.

Stop when the indexes meet. Going on past the middle swaps every pair back, and the words come out in their first order again.
