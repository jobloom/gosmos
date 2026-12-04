# Algorithm Practice: syllabus

Optional, independent practice after Go Foundations (#93). It is a separate course so every
existing course/chapter/lesson slug and learner-progress identity stays unchanged. It appears
after the existing courses in the Apogee sidebar, and can be opened whenever its prerequisites
are familiar. The story adds no dates, stations, satellites or operational measurements.

Prerequisites: functions, conditionals, loops, slices, maps, strings/runes, multiple returns.
All four lessons are `code_tests`, standard library only, with compiling starters that fail
useful result assertions, three progressive hints and explained reference solutions.

| Lesson | Slug | Objective and scenario | Contract and checks | Difficulty |
| --- | --- | --- | --- | --- |
| FizzBuzz Checklist | `fizzbuzz-checklist` | Combine overlapping divisibility rules for Mirela's training checklist | `FizzBuzz(int) []string`: 1..n in order; 15 before 3/5; nonpositive inputs empty; explicit cases through 100 | 3 |
| A Mirrored Label | `mirrored-label` | Compare from both ends without confusing UTF-8 bytes with runes | `IsPalindrome(string) bool`: valid UTF-8; empty/single, odd/even, accents, another script, emoji; case/punctuation/whitespace preserved; no normalization | 4 |
| Fibonacci Without Overflow | `fibonacci-without-overflow` | Carry a sequence in two values and enforce a numeric boundary | `Fibonacci(int) (uint64, bool)`: F(0)=0, F(1)=1, indices 0..93; otherwise (0,false); cases through F(93) and out-of-range inputs | 4 |
| Distinct Log Words | `distinct-log-words` | Track membership in a map and first-seen order in a slice | `DistinctWords(string) []string`: Unicode whitespace, strings.ToLower, stable order; punctuation retained; no normalization or full case folding | 4 |

## Authoring status

All four packages and the course opening, briefing/debrief and field-guide cards are written.
Validation uses pkgcheck (30 runs and race checks), library check/teaching verification/drift,
and the repository's Go/Swift tests. Existing course content and progress identifiers are not
renamed. The built SQLite library remains generated and untracked.

## Changes in writing and review

- Specify exact text behavior: rune-sequence palindromes, Unicode lowercase distinct words,
  punctuation retained, no normalization, and stable first-occurrence order.
- Use uint64 with an explicit 0..93 Fibonacci range and reject invalid indices before work.
  The reference loop stops at F(n), so F(94) is never needed for a supported input.
- Accept both nil and empty slices for empty list results; checks grade the contract rather
  than one slice-allocation strategy.
