# Apogee story bible: the practice set

### Algorithm Practice: the practice set

Four new engineers start at Apogee on Monday 3 September 2029, the first engineers to start
since the investors' week. In their first two weeks each of them works through **the practice
set**: fifteen small problems Nkem collected, each one Go function with read-only checks that
call it. Nobody has ever solved the set against its own checks, and Nkem won't hand out a check
that nobody has passed: a check that fails a right answer costs a new engineer their first
afternoon, and one that passes a wrong answer teaches them the wrong thing. On Monday 20 August
she asks the learner to be the new engineers' buddy, as she was the learner's on their first
day, and to solve every problem first. The learner's new badge says **Engineering Mentor**,
still No. 039, based at Port Ellery headquarters, since Monday 20 August 2029.

Story time runs from Monday 20 August to Friday 31 August 2029: two chapters of a week each.
The new engineers start on Monday 3 September, in the finale's debrief. They are never named,
and lessons give them no badge numbers. No new people, places, satellites or customers are
introduced. Nkem carries the course; in chapter 2 each of the team brings one problem from
their own work (Tomás two), and the beat that opens a lesson is theirs.

The course comes last in the library, but its problems need only the Go of Go Foundations
(functions, loops, `switch`, slices, maps, strings and runes, errors, sorting, function
values), so a learner can take it any time after Season 1. The opening and the lessons mention
no event of Seasons 2 to 7 or the capstone, so nothing is spoiled for a learner who comes
straight from Go Foundations.

In plain words, for the opening: new engineers are coming, their practice problems have
never been tried against their own checks, and you try every one of them first.

#### The two weeks, chapter by chapter

Everything happens at Port Ellery headquarters, at the backend desks beside the Fishbowl.

| Ch | Days (2029) | Who brings what | What is at stake |
|---|---|---|---|
| 1 | Mon 20 – Fri 24 Aug | Nkem: the seven classics every practice set has, from FizzBuzz to the most common words. Tomás made sure Fibonacci is in it, Paz the palindromes, and Yusra brings Hollis's capitals | The set goes out in two weeks, and a check that fails a right answer costs a new engineer their first afternoon |
| 2 | Mon 27 – Fri 31 Aug | The team: Nkem asked everyone for one problem from their own work, and eight arrived over the weekend (below) | Each must be solved against its checks by Friday, before the new engineers open the set on Monday 3 September |

**Chapter 1 ends** on Friday 24 August: the seven classics pass their checks, and Nkem moves
them into the set. Nkem: "Seven solved, none of them by luck. Next week, the team's."

**The finale** (chapter 2's debrief): on Monday 3 September the four new engineers open the
set. By Friday each of them has passed FizzBuzz, two have reached Ingrid's archive, and no
right answer has been failed. Nkem pins the list of solved problems by the Fishbowl's door:
"Every check counts."

#### The problems

Each problem is one function in `main.go`, checked by a read-only `main_test.go`. The table
gives the lesson, who brings it and the function as the learner writes it.

| Lesson | Problem | Brought by | Function |
|---|---|---|---|
| 1.1 | FizzBuzz, printed from 1 to 15 | Nkem | `main` |
| 1.2 | FizzBuzz from a list of rules (3 `Fizz`, 5 `Buzz`, 7 `Bazz`) | Nkem | `label(n int, rules []Rule) string` |
| 1.3 | Fibonacci numbers, F(0) = 0 and F(1) = 1, up to F(93) | Tomás's notebook | `fibonacci(n int) (uint64, error)` |
| 1.5 | Palindromes, rune by rune | Paz | `isPalindrome(s string) bool` |
| 1.6 | Words in reverse order | Nkem, with Sunniva's weather line | `reverseWords(s string) string` |
| 1.7 | Each word once, in the order it first appears | Yusra, with Hollis's subject lines | `distinctWords(s string) []string` |
| 1.9 | The most common words | Yusra's inbox | `topWords(s string, k int) []string` |
| 2.1 | Anagrams | Paz's game for the long nights | `isAnagram(a, b string) bool` |
| 2.2 | The greatest common divisor | Tomás's notebook | `gcd(a, b int) int` |
| 2.3 | Run-length encoding | Sunniva's wind log | `encode(s string) string` |
| 2.4 | Brackets that close | Mirela | `balanced(s string) bool` |
| 2.6 | The primes below 100, by a sieve | Joss's first programming course | `main` |
| 2.7 | Years in Roman numerals | Tomás's plaque | `roman(year int) (string, error)` |
| 2.8 | Two files whose sizes add up | Yusra, from Furrowlight's allowance | `twoSum(sizes []int, target int) (int, int, bool)` |
| 2.9 | Binary search: the next pass in ten reads | Ingrid's archive | `nextPass(n int, aos func(int) int, t int) int` |

The rules each problem states, and its checks hold:

- **FizzBuzz** (1.1, 1.2): multiples of 3 say `Fizz`, of 5 `Buzz`, of both `FizzBuzz`, and the
  rest their number. From a list, each rule that divides the number adds its word, in the
  list's order (`BuzzFizz` when 5 is listed first); no match gives the number as text.
- **Fibonacci** (1.3): `uint64` holds up to 18,446,744,073,709,551,615 and wraps past it without
  any error. F(93) = 12,200,160,415,121,876,738 is the largest Fibonacci number it holds;
  F(94) = 19,740,274,219,868,223,167 is not. Any `n` outside 0 to 93 returns 0 and an error.
- **Palindromes** (1.5): the same runes read from either end. Case, spaces and punctuation
  count (`Level` is not one); an empty word and one rune are. No Unicode normalization.
- **Words in reverse** (1.6): `strings.Fields` words, reversed, one space apart.
- **Distinct words** (1.7): `strings.Fields` words, lowercased with `strings.ToLower`, each
  once, in the order of its first appearance; punctuation stays part of a word.
- **The most common words** (1.9): `strings.Fields` words, lowercased and counted; most common
  first, ties in alphabetical order; at most `k`, all of them when there are fewer.
- **Anagrams** (2.1): the same runes the same number of times once both are lowercased.
- **Greatest common divisor** (2.2): of two numbers that are never negative; `gcd(n, 0)` is
  `n` and `gcd(0, 0)` is 0. Tomás's notebook works one example by hand: 1,071 and 462 give 21.
- **Run-length encoding** (2.3): each run of the same rune as its length and the rune
  (`CCCCWWS` → `4C2W1S`, `CWC` → `1C1W1C`); runs can be longer than 9.
- **Brackets** (2.4): `(`, `[` and `{` each closed by its own partner, the newest first, and no
  closer without an opener; every other rune is ignored.
- **The sieve** (2.6): prints `[2 3 5 … 97]`, then `25 primes below 100`.
- **Roman numerals** (2.7): greedy, from the table M 1000, CM 900, D 500, CD 400, C 100,
  XC 90, L 50, XL 40, X 10, IX 9, V 5, IV 4, I 1. Only 1 to 3999 can be written; any other
  year returns an empty string and an error.
- **Two sizes that add up** (2.8): the positions `i < j` of two different files whose sizes add
  up to the target, and `true`; `0, 0, false` when none do. At most one pair adds up.
- **Binary search** (2.9): the position of the first pass whose AOS is at or after `t`, or `n`
  when there is none, reading AOS times only through `aos(i)`; at most 10 reads for 1,000
  passes (as many reads as `n` has binary digits).

#### The team's facts

- **Sunniva's wind log** at Ystmark has one letter a minute: `C` for calm, below 50 km/h; `W`
  for windy, from 50 km/h; `S` for stowed, from 72 km/h. An hour of calm is sixty `C`s, and the
  backhaul is slow: "Backhaul slow. Wind log repeats. Send less."
- **Sunniva's weather line** in 1.6: "Wind 64 gusts 81", her words from the cast list.
- **Paz's game**, for the long nights at Salar Quieto: anagrams, Spanish ones too (`amor` and
  `Roma`). Her palindromes: `reconocer`, and `été` because accents count.
- **Hollis's subject lines** arrive in capitals: `MISSING CHUNKS missing chunks AGAIN`.
- **Tomás's plaque**, brass, for the lobby: "Apogee · founded MMXXIII". He wants any year
  written the same way, so the next plaque needs no notebook: 2029 is MMXXIX.
- **Joss's first programming course** at Kessick Polytechnic began with the primes below 100,
  found by crossing out: the sieve of Eratosthenes.
- **Yusra's allowance**: Furrowlight's monthly delivery allowance has 600 MB left, and Hollis
  wants it used exactly, by two files. Sizes are whole megabytes.
- **Ingrid's archive** in 2.9: 1,000 passes from passplan's pass archive, sorted by AOS, given
  as seconds after midnight UTC; passes 498 and 499, counting from 0, share their AOS (two dishes,
  one second), where a search that stops at the first equal AOS it reads finds the second.
  Every read is a trip to disk. Ingrid: "A thousand passes, ten reads. Questions after LOS."

#### The opening

Monday 20 August 2029, at the backend desks. Four new engineers start on Monday 3 September,
and their practice set has never been solved against its own checks; the badge (Engineering
Mentor); the set, the classics in week one and the team's problems in week two; why every
check matters; the cast who bring problems (Nkem, Yusra, Tomás, Paz, Sunniva, Mirela, Ingrid);
and the first assignment, FizzBuzz, with a seat saved beside Nkem. The words of the first
week: the practice set and a check.

#### How the lessons test it

- Every problem but 1.1 and 2.6 is a `code_tests` lesson: the learner writes one function, and
  a read-only `main_test.go` calls it. Messages read `call = got, want want`, with `%q` for
  strings and string slices and `%v` otherwise. More than three cases go in a table, named from
  the story, run with `t.Run`.
- A result a map could put in the wrong order (1.7, 1.9) is checked 20 times in each case,
  because a map's order changes from run to run and one lucky run proves nothing. One run of a
  small map comes out in the order it was filled more often than not (75% of runs for three
  keys), so the cases have four or more words too.
- A check of sorting has a case with more than 12 different values (1.9): Go sorts 12 or fewer by
  insertion, which keeps equal values in their order, so a two-pass sort would pass by luck.
- 1.3 and 2.7 check both results: the value with a nil error inside the range, and the zero
  value with an error outside it.
- 2.9 counts reads: the test hands `nextPass` a function that counts every call, and a search
  may read no more than `n` has binary digits (10 for 1,000). The starter is a correct linear
  scan, which fails only that count. A read outside 0 to `n`-1, or more reads than there are
  passes, stops the case at once with a message of its own, so a loop that never ends fails in
  milliseconds instead of at the 10-second limit.
- 1.1 and 2.6 are `code` lessons: the program's output, compared with `expected_output.txt`.
- Every line of `main.go`, starter and solution, stays within 66 columns, a tab counting 4: the
  app's editor wraps longer lines in a 1,400-point window (chapter 1's calibration).
