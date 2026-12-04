Two uint64 values are enough to carry the sequence forward. The early range check rejects unsupported indices, and the loop stops before an unnecessary F(94) could overflow.
