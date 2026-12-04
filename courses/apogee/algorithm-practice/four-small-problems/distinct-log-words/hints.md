Use strings.Fields rather than splitting on one space. Fields also handles tabs, newlines and other Unicode whitespace.

Lowercase a word before checking whether you have seen it. Use the normalized spelling as the map key.

Append a word to the result when it first enters the map. Return that slice, rather than collecting the map's keys afterwards.
