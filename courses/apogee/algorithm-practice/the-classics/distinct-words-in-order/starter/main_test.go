package main

import (
	"slices"
	"testing"
)

func TestDistinctWords(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want []string
	}{
		{"Hollis in capitals", "MISSING CHUNKS missing chunks AGAIN", []string{"missing", "chunks", "again"}},
		{"first appearance wins", "late PASS Late data pass chunk", []string{"late", "pass", "data", "chunk"}},
		{"not alphabetical", "YST PEL SQT LAN CWR", []string{"yst", "pel", "sqt", "lan", "cwr"}},
		{"punctuation stays", "CHUNKS, chunks chunks,", []string{"chunks,", "chunks"}},
		{"tabs and newlines", "WHERE\tare\nTHE chunks where ARE", []string{"where", "are", "the", "chunks"}},
		{"capitals with accents", "ÉTÉ été AÑO año", []string{"été", "año"}},
		{"an empty subject", "", nil},
		{"only spaces", " \t\n", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// A map's order changes from run to run, so one lucky run proves nothing.
			for range 20 {
				if got := distinctWords(c.s); !slices.Equal(got, c.want) {
					t.Fatalf("distinctWords(%q) = %q, want %q", c.s, got, c.want)
				}
			}
		})
	}
}
