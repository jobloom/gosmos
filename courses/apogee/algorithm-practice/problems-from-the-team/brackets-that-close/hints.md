Walk `s` with `range` and push `(`, `[` and `{` onto a `[]rune`; any rune that isn't a bracket changes nothing.

On a closer, the stack must not be empty, and its last rune must be the matching opener; then take that rune off. A small map from each closer to its opener saves three `if`s.

When the walk ends, anything still on the stack was never closed.
