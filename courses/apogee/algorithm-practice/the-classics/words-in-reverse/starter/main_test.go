package main

import "testing"

func TestReverseWords(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want string
	}{
		{"Sunniva's weather", "Wind 64 gusts 81", "81 gusts 64 Wind"},
		{"an odd number of words", "Dish 1 stowed", "stowed 1 Dish"},
		{"two words", "Coffee holding", "holding Coffee"},
		{"one word", "Stowed", "Stowed"},
		{"extra spaces", "  Dish  1   stowed ", "stowed 1 Dish"},
		{"tabs and newlines", "Wind\t30\nSky clear", "clear Sky 30 Wind"},
		{"nothing at all", "", ""},
		{"only spaces", "   ", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := reverseWords(c.s); got != c.want {
				t.Errorf("reverseWords(%q) = %q, want %q", c.s, got, c.want)
			}
		})
	}
}
