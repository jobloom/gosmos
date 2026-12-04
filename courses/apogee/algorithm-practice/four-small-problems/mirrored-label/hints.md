Convert the string to runes before indexing it. A rune can occupy several bytes in the original string.

Keep one index at each end. Compare the two runes, then move both indices inward.

Return false at the first unequal pair. If no pair differs, return true; an empty string needs no comparisons.
