## What does run-length encoding make of `CWWC`?

- [ ] `2C2W`
  > That counts each letter in total. A run ends when the letter changes, so the two `C`s are separate runs.
- [x] `1C2W1C`
  > Three runs: one `C`, two `W`s and one `C`, each written as its length and its letter.
- [ ] `C2WC`
  > Every run gets its length written, even a run of one.

## By this lesson's rules, what does `encode` return for twelve `C`s in a row?

- [ ] `C12`
  > The length comes first, then the letter.
- [ ] `9C3C`
  > That splits a long run so every length fits in one digit; here a run is written whole, so its length can have two digits.
- [x] `12C`
  > One run of twelve: `strconv.Itoa(12)` writes its length, then the letter follows.

## What is left on the stack after the loop?

- [x] One `(`, so the text is not balanced
  > The `)` took off the newest `(`, and the first one is still waiting, so `(()` leaves an opener behind.
- [ ] Nothing: every `(` was closed
  > Two `(` went on, and only one `)` took one off.
- [ ] Two `(`s, because `)` never takes anything off
  > The `else` branch shrinks the slice by one, which takes off the newest `(`.
