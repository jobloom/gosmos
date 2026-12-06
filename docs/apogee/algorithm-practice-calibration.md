# Algorithm Practice: calibration chapter

This is the first chapter, The Classics, written, built and read in the app before the rest of
the course was written. The complete lessons live in
`courses/apogee/algorithm-practice/the-classics/`: starters, read-only tests, solutions, hints,
solution notes and quiz answers. The plan is `algorithm-practice.md`; the world and the
problems' rules are in `story/practice.md`.

## Calibration decisions

Checked on 6 December 2026 with Go 1.27.3 (darwin/arm64). All nine packages passed
`scripts/pkgcheck.sh` (each solution 30 runs in a row, the six test lessons also 3 runs under
`-race`); `library check`, `verify --teaching` and `drift` passed for the course. Every lesson,
the opening, Mission Control with the briefing, the field guide, a term card, a teaser after a
pass and the chapter's debrief were drawn with `app/scripts/snapshot.sh` and read in dark, and
the first lesson and a quiz in light too. What chapter 1 settled for chapter 2:

- **Code fits the editor.** In a 1,400-point window the app's editor shows about 66 columns
  before it wraps a line, so every line of `main.go`, starter and solution, stays within 66
  columns (a tab counts 4), doc comments included. Test tables may run longer, as Go
  Foundations' do: the learner only reads them.
- **One function, one test, a table of cases.** Every problem but the printed ones is a
  function with a read-only `main_test.go`. Messages read `call = got, want want`, with `%q`
  for strings and string slices (`["chunks," "chunks"]` shows the punctuation and spaces a `%v`
  hides) and `%v` otherwise; two results read `fibonacci(94) = 1293530146158671551, <nil>;
  want 0 and an error`.
- **One lucky run proves nothing.** A result a map could put in the wrong order is checked 20
  times per case, with at least one case of four or more distinct words: one run of a small map
  comes out in the order it was filled 88% of the time for two keys, 75% for three, 62% for four
  and 50% for five. A solution that collects the map's keys failed 500 runs in 500 (1.7), and one
  that sorts by count with no tie-break failed 300 in 300 (1.9). Correct alternatives pass:
  `slices.Contains` instead of a map, `sort.Slice` instead of `slices.SortFunc`,
  `slices.Reverse`, a reversed copy compared whole, and PR #94's Fibonacci loop.
- **Sorting needs more than 12 values.** Go sorts 12 or fewer by insertion, which keeps equal
  values in their order, so sorting alphabetically and then by count with an unstable sort
  passed 1.9 300 runs in 300 until review added an inbox of 13 different words.
- **A range is a contract with an error.** Fibonacci returns 0 and an error outside 0 to 93; the
  test checks both results, so a missing check (F(94) wraps to 1,293,530,146,158,671,551), a
  check at 92, a missing negative check and a check that returns the wrapped value with its
  error all fail. Nothing claims to test "without overflow".
- **Starters fail for the lesson's reason, readably.** A starter returns a zero value, its input,
  a partial result or holds one `TODO`; none panics, and each failure names the call, what came
  back and what was wanted. Mutants for each lesson (the first rule only, bytes instead of
  runes, `strings.ToLower` on a palindrome, characters reversed instead of words, swaps past the
  middle) fail with the case that shows why. Review found one that didn't: a palindrome check of
  the two ends alone, which `arena` now refuses.
- **Readmes.** A beat of one or two sentences with one person, the idea, an example about
  something else, and a `## Your task` of one or two sentences. Quiz readmes need a sentence on
  the later questions to reach 60 words. Problem names a newcomer may not know (FizzBuzz,
  Fibonacci number, palindrome) are in the field guide beside the world's words.
- **Seeing it on this Mac.** The window can't be taller than the 832-point screen, so the first
  lesson's readme, below its briefing, is cut at its task; it was read whole in a throwaway
  library that moves the lesson after the others, where no briefing shows.

| Lesson | Type | The starter fails with | Readme |
|---|---|---|---|
| 1.1 `fizz-buzz-fizzbuzz` | code | prints 1 to 15, no words | 111 words |
| 1.2 `fizzbuzz-from-a-list` | code_tests | `label(9, [{3 Fizz} {5 Buzz}]) = "9", want "Fizz"` | 115 words |
| 1.3 `fibonacci-up-to-93` | code_tests | `fibonacci(1) = 0, <nil>; want 1, nil` and `fibonacci(94) = 0, <nil>; want 0 and an error` | 133 words |
| 1.4 `quick-check-remainders-limits` | quiz | | 75 words |
| 1.5 `palindromes-rune-by-rune` | code_tests | `isPalindrome("") = false, want true` | 113 words |
| 1.6 `words-in-reverse` | code_tests | `reverseWords("Wind 64 gusts 81") = "Wind 64 gusts 81", want "81 gusts 64 Wind"` | 107 words |
| 1.7 `distinct-words-in-order` | code_tests | `distinctWords("MISSING CHUNKS missing chunks AGAIN") = ["MISSING" "CHUNKS" "missing" "chunks" "AGAIN"], want ["missing" "chunks" "again"]` | 116 words |
| 1.8 `quick-check-runes-maps` | quiz | | 70 words |
| 1.9 `most-common-words` | code_tests | `topWords("late data LATE pass late data chunk", 3) = [], want ["late" "data" "chunk"]` | 134 words |

Word counts include code and exclude the front matter.

## The lessons

Each lesson's readme as the learner reads it; its own `## Your task` heading is shown one level
down here.

### 1.1 Fizz, Buzz, FizzBuzz

`fizz-buzz-fizzbuzz` · code

Monday morning at the backend desks. Nkem's practice set opens where most practice sets do, with FizzBuzz, and you solve it before any new engineer meets it.

The `%` operator gives the remainder of a division, so `n%3 == 0` means 3 divides `n`. A `switch` with no value runs only its first true case, so a case that overlaps the others has to come first:

```go
switch {
case n%2 == 0:
	fmt.Println(n, "is even")
default:
	fmt.Println(n, "is odd")
}
```

#### Your task

Change the loop to print `Fizz` for multiples of 3, `Buzz` for multiples of 5, `FizzBuzz` for multiples of both, and the number for the rest.

### 1.2 FizzBuzz From a List

`fizzbuzz-from-a-list` · code_tests

Nkem adds a third rule to FizzBuzz: 7 says `Bazz`. With a case for every combination, three rules need seven cases, and a fourth would need fifteen.

Keep the rules as data instead, a slice of divisors and words, and build the label up: every rule that divides the number adds its word. `FizzBuzz` is then `Fizz` followed by `Buzz`, and no case of its own. Adding to a string looks like this:

```go
code := "PE"
code += "L"
fmt.Println(code) // PEL
```

#### Your task

Complete `label` so it joins the words of every rule in `rules` that divides `n`, in the list's order, and returns `n` as text only when none does.

### 1.3 Fibonacci Up to 93

`fibonacci-up-to-93` · code_tests

Tomás made sure his favorite from the battered notebook is in the set: Fibonacci numbers, 0 and 1 and then each the sum of the two before it. "They grow like gossip in the Fishbowl!"

A `uint64` holds whole numbers up to 18,446,744,073,709,551,615, and F(93) is the last Fibonacci number that fits. Check `n` before adding anything: Go doesn't stop a sum that passes the limit, and the result wraps around to a smaller, wrong number, with no error.

```go
var b uint8 = 250
b += 10
fmt.Println(b) // 4: past 255, it wraps
```

#### Your task

Complete `fibonacci` so it returns F(n) for `n` from 0 to 93, working up from F(0) = 0 and F(1) = 1 in a loop. For any other `n`, return 0 and an error.

### 1.4 Quick Check: Remainders and Limits

`quick-check-remainders-limits` · quiz

Before lunch, Nkem asks three quick questions about the first three problems. The first is about this `switch`, written in a hurry:

```go
switch {
case n%3 == 0:
	fmt.Println("Fizz")
case n%15 == 0:
	fmt.Println("FizzBuzz")
}
```

The other two are about the list of rules and the largest number a `uint64` holds.

#### Your task

Pick one answer for each question, then press **Submit**. A wrong pick shows you the right one, and why.

### 1.5 Palindromes, Rune by Rune

`palindromes-rune-by-rune` · code_tests

A voice memo from Paz at Salar Quieto: "Hola from 3,840 meters! A palindrome reads the same both ways, like *reconocer*. Make the check work for my words too, accents and all!"

A Go string is bytes, and a letter such as `é` or `ñ` takes two of them, so indexing a string goes byte by byte. Convert it to a `[]rune` first, where each of these letters is a single rune.

```go
word := "año"
fmt.Println(len(word))         // 4
fmt.Println(len([]rune(word))) // 3
```

#### Your task

Complete `isPalindrome` so it reports whether `s` has the same runes read from either end. Case, spaces and punctuation all count, so `Level` is not a palindrome.

### 1.6 Words in Reverse

`words-in-reverse` · code_tests

Nkem put this problem right after Paz's on purpose: the same walk from both ends, on words instead of letters, swapping instead of comparing.

`strings.Fields` has already split the text into a slice of words, and `strings.Join` puts them back with one space between. Reversing the slice in place means swapping its two ends, then the next two in, until the swaps meet in the middle. Go swaps two values in one assignment:

```go
first, last := "PEL", "YST"
first, last = last, first
fmt.Println(first, last) // YST PEL
```

#### Your task

Replace the `TODO` in `reverseWords` with a loop that reverses the order of `words`.

### 1.7 Distinct Words in Order

`distinct-words-in-order` · code_tests

Yusra brings the next problem from her inbox, where Hollis's subject lines arrive in capitals: "TL;DR: I need each word once, in the order he first used it."

A `map[string]bool` remembers which words you have met, but a `range` over a map visits its keys in no fixed order, so the map can't tell you which came first. Keep the order in a slice, and use the map only to ask "met it before?":

```go
met := map[string]bool{"yst": true}
if !met["cwr"] {
	fmt.Println("first time: cwr")
}
```

#### Your task

Complete `distinctWords` so it returns each word of `s` once, lowercased with `strings.ToLower`, in the order of its first appearance. Punctuation stays part of a word.

### 1.8 Quick Check: Runes and Maps

`quick-check-runes-maps` · quiz

Before the week's last problem, Nkem asks three questions about the three before it. The first two are about this code:

```go
word := "été"
fmt.Println(len(word))
met := map[string]bool{}
for _, w := range strings.Fields("b a c a") {
	met[w] = true
}
```

The last is about splitting text into words, as the last two problems did.

#### Your task

Pick one answer for each question, then press **Submit**.

### 1.9 The Most Common Words

`most-common-words` · code_tests

Friday. Yusra's last classic comes from her inbox: "TL;DR: which words do customers use most? The top three, and the same list every time I ask."

Count the words in a `map[string]int`, then copy its keys into a slice and sort that, so the order no longer depends on the map. Sort by count, largest first, and when two counts tie, by the word itself, so every run gives the same list. `slices.SortFunc` sorts with a comparison you write:

```go
modes := []string{"NOMINAL", "SAFE", "DETUMBLE"}
slices.SortFunc(modes, func(a, b string) int {
	return cmp.Compare(len(a), len(b))
})
fmt.Println(modes) // [SAFE NOMINAL DETUMBLE]
```

#### Your task

Complete `topWords` so it returns the `k` most common words of `s`, lowercased, most common first, with ties in alphabetical order. Return them all when there are fewer than `k`.
