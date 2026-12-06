package main

import "testing"

func TestRoman(t *testing.T) {
	cases := []struct {
		name string
		year int
		want string
	}{
		{"the founding year", 2023, "MMXXIII"},
		{"this year", 2029, "MMXXIX"},
		{"the first year", 1, "I"},
		{"one before five", 4, "IV"},
		{"one before ten", 9, "IX"},
		{"ten and four", 14, "XIV"},
		{"forty-nine", 49, "XLIX"},
		{"ninety-nine", 99, "XCIX"},
		{"every pair of hundreds", 444, "CDXLIV"},
		{"the longest", 3888, "MMMDCCCLXXXVIII"},
		{"the largest", 3999, "MMMCMXCIX"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := roman(c.year)
			if got != c.want || err != nil {
				t.Errorf("roman(%d) = %q, %v; want %q, nil", c.year, got, err, c.want)
			}
		})
	}
}

func TestRomanOutOfRange(t *testing.T) {
	cases := []struct {
		name string
		year int
	}{
		{"no year zero", 0},
		{"one past the largest", 4000},
		{"a negative year", -5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := roman(c.year)
			if got != "" || err == nil {
				t.Errorf("roman(%d) = %q, %v; want \"\" and an error", c.year, got, err)
			}
		})
	}
}
