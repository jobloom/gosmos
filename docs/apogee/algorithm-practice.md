# Algorithm Practice: syllabus

**Authoring status:** both chapters are implemented as 18 lessons. Chapter 1, the calibration
chapter, was written, built and read in the app on 6 December 2026 before chapter 2 was written;
its lessons and what it settled are in `algorithm-practice-calibration.md`. Each chapter was then
checked lesson by lesson against `docs/authoring.md`'s review checklist by someone who didn't
write it, and every lesson, the opening, both briefings and debriefs and the field guide were
read in the app. The lessons in `courses/apogee/algorithm-practice/` are the source of truth;
the larger differences from this plan are listed under "Changes in writing and review" at the
end.

The practice course of the Apogee series, story time 20 to 31 August 2029, after the capstone.
The world, the characters, the code and the writing rules are in `story.md`, whose part
"Algorithm Practice: the practice set" (`story/practice.md`) fixes the problems, their rules
and the team's facts. The course comes last in the library, but needs only the Go of Go
Foundations, so it can be taken any time after Season 1 (issue #93).

- **Title:** Algorithm Practice
- **Slug:** `algorithm-practice` · **Kind:** Course
- **Short description:** Solve fifteen classic practice problems in Go, from FizzBuzz to binary
  search, before Apogee's new engineers meet them.
- **Description:** Four new engineers start at Apogee on Monday 3 September, and the practice
  set they will work through has never been solved against its own checks. As their mentor,
  you solve every problem first. Week one brings the classics: FizzBuzz, Fibonacci numbers up
  to the largest a uint64 holds, palindromes compared rune by rune, words in reverse, each word
  once in the order it first appears, and the most common words. Week two brings a problem from
  each of the team: anagrams, the greatest common divisor, run-length encoding, brackets that
  close, a sieve for primes, Roman numerals, two file sizes that add up, and a binary search
  that finds the next pass in ten reads. Every problem needs only the Go of Go Foundations, and
  every check runs on your Mac with the standard library.
- **Story:** the opening, each chapter's briefing and debrief, and the field guide are in the
  course's story package (`author export --story`), told as `docs/storytelling.md` says.

## At a glance

| # | Chapter | Slug | Go and techniques | Lessons | code | tests | quiz |
|---|---|---|---|---|---|---|---|
| 1 | The Classics | `the-classics` | `%` and `switch`, rules as data, a pair carried forward, a range check with an error, runes from both ends, a slice reversed in place, a map as a set beside a slice for order, counting and sorting with a tie-break | 9 | 1 | 6 | 2 |
| 2 | Problems from the Team | `problems-from-the-team` | counting runes, Euclid's remainders, runs, a slice as a stack, a sieve, a greedy table, a map from value to position, binary search | 9 | 1 | 7 | 1 |
| | **Total** | | | **18** | **2** | **13** | **3** |

Mix: 11.1% code, 72.2% code_tests, 16.7% quizzes (83.3% hands-on). Difficulty rises from 2 to
6. Each lesson is one problem and one idea. Every quiz comes right after the lessons it checks.

## How to read a lesson entry

As in `go-foundations.md`: each entry gives its slug, type and difficulty, then the
**Objective**, the **Scenario** (the story beat, in one sentence), the **Exercise** (what the
starter has and what the learner writes) and the **Check** (the expected output, the test
cases or the right answers). The rules each problem states are in `story/practice.md`, "The
problems". Starters build and fail for the lesson's reason; readmes stay within 60 to 200
words, and `## Your task` within one to three sentences.

---

## Chapter 1 · The Classics

`the-classics` · 9 lessons: 1 code, 6 code_tests, 2 quizzes · Monday 20 – Friday 24 August

Solve the classic practice problems with the Go of Go Foundations: FizzBuzz with a `switch`,
then from a list of rules; Fibonacci numbers up to the largest a `uint64` holds; palindromes
compared rune by rune; words in reverse; each word once, in the order it first appears; and the
most common words, counted in a map and sorted the same way every time.

**Story arc.** Monday at the backend desks: four new engineers start in two weeks, and Nkem's
practice set has never been solved against its own checks. This week, the classics every set
has. Tomás made sure his favorite is in it, Paz sends palindromes from Salar Quieto, and Yusra
brings Hollis's capitals. By Friday the seven classics pass, none of them by luck.

#### 1.1 Fizz, Buzz, FizzBuzz
`fizz-buzz-fizzbuzz` · code · difficulty 2
- **Objective:** Use `%` to test divisibility, and order a `switch`'s cases so the one that
  overlaps the others comes first.
- **Scenario:** Nkem's practice set opens where most do, with FizzBuzz.
- **Exercise:** The starter prints the numbers 1 to 15; you print `Fizz`, `Buzz` and
  `FizzBuzz` in place of the multiples of 3, 5 and both.
- **Check:** `1`, `2`, `Fizz`, `4`, `Buzz`, `Fizz`, `7`, `8`, `Fizz`, `Buzz`, `11`, `Fizz`,
  `13`, `14`, `FizzBuzz`, one a line.

#### 1.2 FizzBuzz From a List
`fizzbuzz-from-a-list` · code_tests · difficulty 3
- **Objective:** Keep rules as data and build a result from every rule that applies, so a new
  rule needs no new case.
- **Scenario:** Nkem adds a third rule, 7 says `Bazz`: with a case for every combination, three
  rules would need seven.
- **Exercise:** `label(n int, rules []Rule) string` returns `n` as text; you join the words of
  every rule that divides `n`, in the list's order, and return the number only when none does.
- **Check:** with 3 `Fizz` and 5 `Buzz`: 1 → `1`, 9 → `Fizz`, 10 → `Buzz`, 15 → `FizzBuzz`;
  with 7 `Bazz` added: 7 → `Bazz`, 21 → `FizzBazz`, 35 → `BuzzBazz`, 105 → `FizzBuzzBazz`; 5
  listed before 3: 15 → `BuzzFizz`; no rules: 15 → `15`.

#### 1.3 Fibonacci Up to 93
`fibonacci-up-to-93` · code_tests · difficulty 3
- **Objective:** Carry two values forward in a loop, and refuse with an error an input whose
  answer doesn't fit the result's type.
- **Scenario:** Tomás's favorite, from his battered notebook: Fibonacci numbers, which grow
  faster than a `uint64` can count.
- **Exercise:** `fibonacci(n int) (uint64, error)` returns `0, nil`; you return F(n) for `n`
  from 0 to 93, and 0 and an error for any other `n`.
- **Check:** F(0) = 0, F(1) = 1, F(2) = 1, F(10) = 55, F(50) = 12586269025,
  F(92) = 7540113804746346429 and F(93) = 12200160415121876738, each with a nil error; 94, 100
  and −1 give 0 and an error (the starter's loop-free `0, nil` fails both).

#### 1.4 Quick Check: Remainders and Limits
`quick-check-remainders-limits` · quiz · difficulty 2
- **Objective:** Check the order of a `switch`'s cases, words built from rules, and what a
  `uint64` does past its largest value.
- **Scenario:** Nkem's three questions before lunch.
- **Exercise:** Three questions; the first about a `switch` that tests 3 before 15.
- **Check:** it prints `Fizz` for 15; 35 with 3, 5 and 7 is `BuzzBazz`; the sum wraps around to
  a smaller, wrong number, with no panic and no error.

#### 1.5 Palindromes, Rune by Rune
`palindromes-rune-by-rune` · code_tests · difficulty 3
- **Objective:** Convert a string to `[]rune` and compare it from both ends toward the middle.
- **Scenario:** Paz's voice memo from Salar Quieto: palindromes, and not only English ones.
- **Exercise:** `isPalindrome(s string) bool` returns `false`; you compare runes from both ends.
- **Check:** `""`, `a`, `ñ`, `level`, `noon`, `reconocer`, `été` and `топот` are palindromes;
  `orbit`, `arena` (only the ends match), `Level` (case counts) and `level ` (a space counts) are
  not. Comparing bytes fails `ñ`, `été` and `топот`.

#### 1.6 Words in Reverse
`words-in-reverse` · code_tests · difficulty 3
- **Objective:** Reverse a slice in place by swapping its two ends and moving inward.
- **Scenario:** Nkem puts the palindrome's walk to work again, on words and swapping this time.
- **Exercise:** `reverseWords(s string) string` splits with `strings.Fields` and joins with
  single spaces, with a `TODO` between; you reverse the words.
- **Check:** `Wind 64 gusts 81` → `81 gusts 64 Wind`; odd and even counts; one word; extra
  spaces, tabs and newlines; an empty string and only spaces → `""`.

#### 1.7 Distinct Words in Order
`distinct-words-in-order` · code_tests · difficulty 4
- **Objective:** Use a map as a set to remember what has been seen, and a slice to keep the
  order, since a map's `range` order is not fixed.
- **Scenario:** Yusra needs each word of Hollis's subject lines once, in the order he first
  used it, and Hollis writes in capitals.
- **Exercise:** `distinctWords(s string) []string` returns `strings.Fields(s)`; you lowercase
  each word and keep only its first appearance.
- **Check:** `MISSING CHUNKS missing chunks AGAIN` → `missing chunks again`; first appearance
  wins; five station codes in an order that isn't alphabetical; punctuation stays (`chunks,`);
  tabs and newlines; accented capitals; empty and blank input → no words. Each case runs 20
  times, so a solution that collects the map's keys can't pass by luck.

#### 1.8 Quick Check: Runes and Maps
`quick-check-runes-maps` · quiz · difficulty 3
- **Objective:** Check bytes against runes, why a map can't give an order, and what
  `strings.Fields` returns.
- **Scenario:** Nkem's check before the week's last problem.
- **Exercise:** Three questions, two about a short program.
- **Check:** `len("été")` is 5; a map's `range` order is not fixed and can change from run to
  run; `strings.Fields("  a  b ")` is `["a" "b"]`.

#### 1.9 The Most Common Words
`most-common-words` · code_tests · difficulty 5
- **Objective:** Count with a map, then sort its keys by count with a tie-break, so the order
  never depends on the map.
- **Scenario:** Friday: Yusra wants the words customers use most, the same list every time she
  asks.
- **Exercise:** `topWords(s string, k int) []string` returns `nil`; you count the lowercased
  words and return the `k` most common, most common first, ties in alphabetical order.
- **Check:** Yusra's inbox, `late data LATE pass late data chunk`, k 3 → `late data chunk` and
  k 2 → `late data`; ties in alphabetical order, at the cut too; ties in a longer inbox of 13
  different words, k 3 → `late again data` (more than 12, so an unstable sort can't keep a
  first pass's alphabetical order by luck); fewer words than `k`; `k` of 0; an empty inbox. Each
  case runs 20 times.

---

## Chapter 2 · Problems from the Team

`problems-from-the-team` · 9 lessons: 1 code, 7 code_tests, 1 quiz · Monday 27 – Friday 31 August

Solve the team's problems, each with one technique: anagrams by counting runes, the greatest
common divisor by Euclid's remainders, run-length encoding, brackets checked with a stack, the
primes below 100 by a sieve, Roman numerals written greedily from a table, two sizes that add up
found with one map lookup each, and binary search.

**Story arc.** Nkem asked everyone for one problem from their own work, and eight arrived over
the weekend: Paz's game, Tomás's notebook and his plaque, Sunniva's wind log, Mirela's brackets,
Joss's first course, Yusra's allowance and Ingrid's archive. The set goes out on Monday 3
September; on Friday, Ingrid's binary search closes it.

#### 2.1 Anagrams by Counting
`anagrams-by-counting` · code_tests · difficulty 4
- **Objective:** Count runes in a `map[rune]int` to compare what two strings hold.
- **Scenario:** Paz's game for the long nights at Salar Quieto: anagrams, Spanish ones too.
- **Exercise:** `isAnagram(a, b string) bool` returns `false`; you count the runes of both,
  lowercased, and compare.
- **Check:** `amor`/`Roma`, `listen`/`silent`, `Listen`/`Silent`, `ÉTÉ`/`téé`, a word with
  itself and two empty strings are anagrams; `orbit`/`orbi`, `orbit`/`orbis`, `ete`/`été` and
  `aab`/`abb` are not (a set of runes, rather than counts, accepts `aab`/`abb`).

#### 2.2 The Greatest Common Divisor
`greatest-common-divisor` · code_tests · difficulty 4
- **Objective:** Repeat a step until a remainder is zero: Euclid's algorithm.
- **Scenario:** Tomás's problem from the oldest page of his notebook.
- **Exercise:** `gcd(a, b int) int` returns 1; you replace `a, b` with `b, a%b` until `b` is 0.
- **Check:** the notebook's 1071 and 462 → 21, either order; 30 and 45 → 15; 17 and 5 → 1;
  12 and 36 → 12; 7 and 7 → 7; 12 and 0, 0 and 12 → 12; 0 and 0 → 0.

#### 2.3 Run-Length Encoding
`run-length-encoding` · code_tests · difficulty 4
- **Objective:** Walk a string once, measuring each run of the same rune.
- **Scenario:** Sunniva's wind log repeats itself over a slow backhaul: "Send less."
- **Exercise:** `encode(s string) string` returns `s`; you write each run as its length and its
  rune.
- **Check:** sixty `C`s → `60C`; `CCCCWWS` → `4C2W1S`; `C` → `1C`; `CWC` → `1C1W1C` (runs,
  not totals); a run of 12; `ééa` → `2é1a`; `""` → `""`.

#### 2.4 Brackets That Close
`brackets-that-close` · code_tests · difficulty 5
- **Objective:** Use a slice as a stack: push openers, and pop each closer's partner.
- **Scenario:** Mirela's problem is about what to refuse: brackets that don't close.
- **Exercise:** `balanced(s string) bool` returns `true`; you check `()`, `[]` and `{}` with a
  stack, ignoring every other rune.
- **Check:** no brackets, one pair, nested, side by side and an empty string are balanced; left
  open, closed twice, closed before opening, crossed pairs `([)]`, the wrong partner `(]` and one
  left open inside `{[()]` are not.

#### 2.5 Quick Check: Runs and Stacks
`quick-check-runs-stacks` · quiz · difficulty 4
- **Objective:** Check runs against totals, how a long run's length is written, and what a stack
  holds.
- **Scenario:** Nkem's three questions on Sunniva's and Mirela's problems, before lunch on
  Tuesday.
- **Exercise:** Three questions; the last about a stack walked over `(()`.
- **Check:** `CWWC` → `1C2W1C`; twelve `C`s → `12C`; one `(` is left, so `(()` is not
  balanced.

#### 2.6 A Sieve for Primes
`a-sieve-for-primes` · code · difficulty 5
- **Objective:** Mark multiples in a `[]bool` instead of dividing: the sieve of Eratosthenes.
- **Scenario:** Joss sends the problem his first programming course at Kessick Polytechnic
  began with.
- **Exercise:** The starter collects every number below 100 that isn't crossed out, but crosses
  nothing out; you replace its `TODO` with the crossing out.
- **Check:** `[2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97]`, then
  `25 primes below 100`.

#### 2.7 The Year in Roman Numerals
`year-in-roman-numerals` · code_tests · difficulty 5
- **Objective:** Write a value greedily from a table, largest first, and refuse what the table
  can't write.
- **Scenario:** Tomás's brass plaque for the lobby says "founded MMXXIII", and he wants any year
  written the same way.
- **Exercise:** `roman(year int) (string, error)` returns `"", nil`, with the table `numerals`
  given; you check the range and write the symbols.
- **Check:** 2023 → `MMXXIII`, 2029 → `MMXXIX`, 1, 4, 9, 14, 49, 99, 444, 3888 → `MMMDCCCLXXXVIII`,
  3999 → `MMMCMXCIX`, each with a nil error; 0, 4000 and −5 give `""` and an error.

#### 2.8 Two Files, One Pass
`two-files-one-pass` · code_tests · difficulty 5
- **Objective:** Find two values that add up to a target in one walk, with a map from each value
  to its position.
- **Scenario:** Yusra: Furrowlight's allowance has 600 MB left, and Hollis wants it used exactly,
  by two files.
- **Exercise:** `twoSum(sizes []int, target int) (int, int, bool)` returns `0, 0, false`; you
  look up each size's complement among the earlier ones.
- **Check:** pairs apart, at the two ends, side by side and of equal sizes; a 300 MB file never
  pairs with itself; no pair, one file and no files give `0, 0, false`.

#### 2.9 Binary Search in Ten Reads
`binary-search-ten-reads` · code_tests · difficulty 6
- **Objective:** Halve the range where the answer can be with every read: binary search.
- **Scenario:** Ingrid's archive is sorted by AOS, and every read is a trip to disk: "A thousand
  passes, ten reads."
- **Exercise:** `nextPass(n int, aos func(int) int, t int) int` scans from the start; you replace
  the scan with a binary search for the first pass at or after `t`.
- **Check:** 1,000 passes: before the first, at the first, between two, at one, at the first of
  two with the same AOS (passes 498 and 499, where a search that stops at an equal AOS finds the
  second), at the last and after the last (→ 1000), each in at most 10 reads; one pass in at
  most 1 read; no passes in none. The starter's scan reads up to 1,000 times.

---

## Changes in writing and review

Where the lessons as built differ from the plan, and why:

- **Chapter 1, in calibration.** The app's editor wraps lines past about 66 columns in a
  1,400-point window, so every line of `main.go` and every doc comment was cut to fit (Fibonacci's
  error now reads `fibonacci: 94 is not in 0 to 93`). Both quiz readmes gained a sentence to reach
  60 words. 1.7's sample in `main` became `MISSING chunks AGAIN missing`.
- **Chapter 1, in review.** 1.5 gained `arena`, where only the ends match: a check of the ends
  alone, or one that returns at the first matching pair, passed every case before. 1.9 gained a
  case with 13 different words: Go sorts 12 or fewer by insertion, which keeps ties in order, so
  sorting alphabetically and then by count with `slices.SortFunc` passed 300 runs in 300 until
  then. 1.3's task says to work up in a loop (plain recursion takes more than 10 s for F(50)),
  and its readme and quiz say a wrapped sum is *smaller*, not small (F(94) wraps to
  1,293,530,146,158,671,551). 1.8's `strings.Split` answer is now exactly what `Split` returns,
  its right answers moved, and Paz's memo opens with her altitude. 1.6's note counts
  `len(words)/2` swaps, true for an odd count too. 1.9's example sorts modes, since a station code
  is always three letters.
- **Chapter 2, in review.** 2.9's test stops a case at once on a read outside the archive or on
  more reads than there are passes, each with its own message: `lo = mid` loops forever, and it
  used to fail only at the 10-second limit with a goroutine dump. 2.4's task says no closer may
  come without an opener, which two cases test. 2.5's first two questions ask what `encode`
  returns, since run-length encoding in general has a variant that drops the 1s. 2.2's readme
  says only the second number shrinks every step, and its note gives both directions of the
  rule. 2.3's example builds `Wind 64.`, not one test's answer, and its cases put the 60-letter
  run after the short ones, so the first failure fits on a line. 2.6 says *larger* multiples,
  and Joss is on Kessick's satellite team without a role from a later season. 2.8's example
  finds the key stored at 0, the case comma-ok exists for. 2.9 says what AOS is at its first use
  outside Ingrid's words.
- **2.1** The accented pair `été`/`tée` is not an anagram; it became `ÉTÉ`/`téé`, which also
  checks that an accented capital is lowercased.
- **2.2** The worked example, 1,071 and 462, is credited to Tomás's notebook rather than to
  Euclid; Tomás says only that Euclid wrote the method down more than two thousand years ago.
- **2.5** The quick check became Quick Check: Runs and Stacks (`quick-check-runs-stacks`): a quiz
  checks the lesson or two before it, so its question on anagram counting gave way to one on how a
  run longer than 9 is written.
- **2.8** A pair side by side joined the cases, beside the pairs apart and at the two ends.
- **2.9** The two passes that share an AOS are 498 and 499, where a search that returns the
  first equal AOS it reads finds the second (at 500 and 501 such a search found the right one by
  luck); the task says two passes can share an AOS.
