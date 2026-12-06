package main

import "testing"

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want bool
	}{
		{"an empty word", "", true},
		{"one letter", "a", true},
		{"one letter, two bytes", "ñ", true},
		{"odd length", "level", true},
		{"even length", "noon", true},
		{"Paz's example", "reconocer", true},
		{"accents off the middle", "été", true},
		{"another alphabet", "топот", true},
		{"not a palindrome", "orbit", false},
		{"only the ends match", "arena", false},
		{"case counts", "Level", false},
		{"a space counts", "level ", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isPalindrome(c.s); got != c.want {
				t.Errorf("isPalindrome(%q) = %v, want %v", c.s, got, c.want)
			}
		})
	}
}
