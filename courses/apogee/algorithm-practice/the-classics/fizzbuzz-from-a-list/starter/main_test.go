package main

import "testing"

func TestLabel(t *testing.T) {
	classic := []Rule{{3, "Fizz"}, {5, "Buzz"}}
	three := []Rule{{3, "Fizz"}, {5, "Buzz"}, {7, "Bazz"}}
	cases := []struct {
		name  string
		n     int
		rules []Rule
		want  string
	}{
		{"no rule divides it", 1, classic, "1"},
		{"a multiple of 3", 9, classic, "Fizz"},
		{"a multiple of 5", 10, classic, "Buzz"},
		{"both classic rules", 15, classic, "FizzBuzz"},
		{"the third rule alone", 7, three, "Bazz"},
		{"3 and 7", 21, three, "FizzBazz"},
		{"5 and 7", 35, three, "BuzzBazz"},
		{"all three rules", 105, three, "FizzBuzzBazz"},
		{"the list's order", 15, []Rule{{5, "Buzz"}, {3, "Fizz"}}, "BuzzFizz"},
		{"no rules at all", 15, nil, "15"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := label(c.n, c.rules); got != c.want {
				t.Errorf("label(%d, %v) = %q, want %q", c.n, c.rules, got, c.want)
			}
		})
	}
}
