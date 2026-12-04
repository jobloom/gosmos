package main

import "testing"

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"empty label", "", true},
		{"one rune", "界", true},
		{"odd length", "level", true},
		{"even length", "noon", true},
		{"different letters", "orbit", false},
		{"case matters", "Level", false},
		{"accented runes", "été", true},
		{"another script", "топот", true},
		{"emoji ends", "🙂a🙂", true},
		{"punctuation stays", "n,o,n", true},
		{"extra punctuation", "level!", false},
		{"whitespace stays", " level", false},
		{"no Unicode normalization", "éxe\u0301", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsPalindrome(tc.text); got != tc.want {
				t.Errorf("IsPalindrome(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}
