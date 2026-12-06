## What does this `switch` print when `n` is 15?

- [ ] `FizzBuzz`
  > It never gets that far: only the first true case runs, and `15%3 == 0` is checked first.
- [x] `Fizz`
  > 15 is a multiple of 3, and the first true case wins, so the multiple-of-15 case is never reached.
- [ ] `Fizz`, then `FizzBuzz`
  > A Go `switch` runs one case only; it never goes on to the next unless that case ends with `fallthrough`.

## With the rules 3 says `Fizz`, 5 says `Buzz` and 7 says `Bazz`, in that order, what is the label of 35?

- [ ] `Buzz`
  > That stops at the first rule that divides 35; the label joins the words of every rule that does.
- [ ] `BazzBuzz`
  > The words come in the list's order, and the rule for 5 is listed before the rule for 7.
- [x] `BuzzBazz`
  > 5 and 7 both divide 35 and 3 doesn't, so the label is their words in the list's order.

## A running program adds two `uint64` values whose true sum is larger than 18,446,744,073,709,551,615. What does Go do?

- [x] It wraps around and keeps a small, wrong number, with no error
  > Go doesn't check unsigned arithmetic for overflow at run time: the result is the true sum minus 2 to the 64th, which is why the range check comes first.
- [ ] It panics with an overflow error
  > Go never panics when an integer sum overflows: the sum just wraps around, silently.
- [ ] It stores the sum as a `float64` instead
  > A variable's type never changes; the sum is a `uint64`, wrong but still a `uint64`.
