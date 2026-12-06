package main

import (
	"strings"
	"testing"
)

func TestEncode(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want string
	}{
		{"the wind picks up", "CCCCWWS", "4C2W1S"},
		{"one minute", "C", "1C"},
		{"runs, not totals", "CWC", "1C1W1C"},
		{"a run past nine", "CCCCCCCCCCCCWW", "12C2W"},
		{"a stow that lasts", "WSSSSSSSSSSW", "1W10S1W"},
		{"an hour of calm", strings.Repeat("C", 60), "60C"},
		{"letters that take two bytes", "ééa", "2é1a"},
		{"no readings", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := encode(c.s); got != c.want {
				t.Errorf("encode(%q) = %q, want %q", c.s, got, c.want)
			}
		})
	}
}
