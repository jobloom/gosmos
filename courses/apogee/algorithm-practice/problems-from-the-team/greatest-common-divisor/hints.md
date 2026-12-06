Each step replaces the pair `a, b` with `b, a%b`. One assignment with two values on each side does both at once.

Loop while `b` isn't 0. When it is, `a` holds the answer, and the cases with a 0 come out right without an `if` of their own.

Try 1071 and 462 by hand: 1071 % 462 is 147, 462 % 147 is 21, and 147 % 21 is 0.
