Check `n` first: below 0 or above 93, return 0 and an error, such as one made with `fmt.Errorf`, before any adding happens.

Keep two numbers, the current one and the next, starting at 0 and 1. At each step the next becomes the current, and the new next is the sum of the two.

Count the steps: after `n` of them the current number is F(n). Try `n` = 2 by hand: 0 and 1, then 1 and 1, then 1 and 2.
