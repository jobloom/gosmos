## What does `fmt.Println(len(word))` print?

- [ ] `3`
  > That is the number of runes, which `len([]rune(word))` gives; `len` of a string counts bytes.
- [x] `5`
  > `len` counts bytes, and each `é` takes two in UTF-8: 2 for `é`, 1 for `t`, 2 for `é`.
- [ ] `6`
  > Only the accented letters take two bytes; `t` takes one.

## Why can't `for w := range met` list `b`, `a` and `c` in the order they first appeared?

- [ ] Because `range` over a map visits the keys in sorted order: `a`, `b`, `c`
  > `fmt` sorts a map's keys when it prints the whole map, but `range` doesn't sort them.
- [ ] Because the map holds `a` twice
  > A map holds each key once; setting `met["a"]` again changes nothing.
- [x] Because a map keeps no order, and `range` can visit its keys in a different order each run
  > Go leaves a map's order unspecified and even varies it on purpose, so a slice has to keep the order.

## What does `strings.Fields("  a  b ")` return?

- [x] `["a" "b"]`
  > `Fields` splits at every run of spaces, tabs and newlines and never returns an empty word.
- [ ] `["" "a" "" "b" ""]`
  > Empty words come from splitting at every single space, as `strings.Split(s, " ")` does; `Fields` drops them.
- [ ] `["a  b"]`
  > `Fields` splits at the spaces between words too, not only at the ends.
