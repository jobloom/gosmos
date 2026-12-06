package main

import (
	"slices"
	"testing"
)

func TestTopWords(t *testing.T) {
	cases := []struct {
		name string
		s    string
		k    int
		want []string
	}{
		{"Yusra's inbox", "late data LATE pass late data chunk", 3, []string{"late", "data", "chunk"}},
		{"the top two", "late data LATE pass late data chunk", 2, []string{"late", "data"}},
		{"a tie goes alphabetical", "pass dish PASS dish orbit", 2, []string{"dish", "pass"}},
		{"a tie at the cut", "b a c b a c d", 2, []string{"a", "b"}},
		{"ties in a longer inbox", "why is our data late again the pass was late and the chunks are missing again our data is late", 3, []string{"late", "again", "data"}},
		{"all different", "YST PEL SQT LAN CWR", 3, []string{"cwr", "lan", "pel"}},
		{"fewer words than k", "Late data", 5, []string{"data", "late"}},
		{"a k of zero", "late late data", 0, nil},
		{"an empty inbox", "", 3, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// A map's order changes from run to run, so one lucky run proves nothing.
			for range 20 {
				if got := topWords(c.s, c.k); !slices.Equal(got, c.want) {
					t.Fatalf("topWords(%q, %d) = %q, want %q", c.s, c.k, got, c.want)
				}
			}
		})
	}
}
