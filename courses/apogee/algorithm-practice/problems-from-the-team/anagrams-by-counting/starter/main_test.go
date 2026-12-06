package main

import "testing"

func TestIsAnagram(t *testing.T) {
	cases := []struct {
		name string
		a, b string
		want bool
	}{
		{"Paz's Spanish pair", "amor", "Roma", true},
		{"an English pair", "listen", "silent", true},
		{"capitals don't count", "Listen", "Silent", true},
		{"a word and itself", "orbit", "orbit", true},
		{"accented capitals", "ÉTÉ", "téé", true},
		{"two empty words", "", "", true},
		{"one letter short", "orbit", "orbi", false},
		{"one letter different", "orbit", "orbis", false},
		{"an accent is another rune", "ete", "été", false},
		{"the same letters, not as often", "aab", "abb", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isAnagram(c.a, c.b); got != c.want {
				t.Errorf("isAnagram(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
			}
		})
	}
}
