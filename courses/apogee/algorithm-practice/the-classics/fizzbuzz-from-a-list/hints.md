Start with an empty string. Walk `rules` in order, and for each rule whose `Divisor` leaves no remainder, add its `Word` to the end.

Don't return inside the loop: 105 needs all three words, so every rule must get its turn.

Only after the loop do you know whether any rule matched. If the string is still empty, return the number as text with `strconv.Itoa`.
