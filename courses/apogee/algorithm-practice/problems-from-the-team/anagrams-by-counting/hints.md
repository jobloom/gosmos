Lowercase both words with `strings.ToLower`, then walk each with `range`, which hands you runes, not bytes.

One map is enough: add 1 for each rune of `a` and take 1 away for each rune of `b`.

The words are anagrams only if every count ends at zero. Walking the map to check that is fine: the order doesn't matter when every entry must be 0.
