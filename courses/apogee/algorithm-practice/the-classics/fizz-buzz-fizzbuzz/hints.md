Inside the loop, ask the questions from the most specific to the least: both 3 and 5 first, then 3, then 5, and the number when nothing matched.

`n%15 == 0` is true exactly when both 3 and 5 divide `n`. In a `switch` with no value after it, each `case` holds a condition, and only the first true one runs.

Look at the last line your program prints: if it says `Fizz`, the multiple-of-3 case came before the multiple-of-15 case and caught 15 first.
