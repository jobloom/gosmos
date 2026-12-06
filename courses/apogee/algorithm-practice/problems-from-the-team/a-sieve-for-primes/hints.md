Walk `n` up from 2. When `crossed[n]` is still `false`, `n` is prime, and its multiples `2*n`, `3*n` and on are not.

An inner loop that starts at `2*n` and adds `n` each time reaches every multiple below `limit`; set `crossed` to `true` for each one.

Starting the inner loop at `n*n` works too, since every smaller multiple of `n` has a smaller prime factor that already crossed it out.
