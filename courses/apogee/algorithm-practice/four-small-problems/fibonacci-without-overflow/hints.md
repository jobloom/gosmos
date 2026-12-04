Check the supported range before doing any work. Handle the zero index separately.

For a positive index, start with previous equal to zero and current equal to one. Current already holds F(1).

Advance the pair only while its index is less than n. Stopping with current at F(n) avoids computing the next, unsupported sum at the upper boundary.
