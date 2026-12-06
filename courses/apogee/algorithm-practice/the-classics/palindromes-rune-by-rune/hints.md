Turn `s` into a `[]rune` first, so a letter such as `é` sits at a single index, however many bytes it takes.

Keep two indexes, one at each end. While they haven't met, compare the runes there, then move both one step toward the middle.

Return `false` at the first pair that differs. If the walk ends without one, the word is a palindrome, even an empty one.
