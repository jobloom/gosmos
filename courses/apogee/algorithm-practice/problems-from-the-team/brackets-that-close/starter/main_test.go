package main

import "testing"

func TestBalanced(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want bool
	}{
		{"no brackets at all", "ping", true},
		{"one pair", "f(x)", true},
		{"nested", "{a: [f(0), g(1)]}", true},
		{"side by side", "()[]{}", true},
		{"nothing at all", "", true},
		{"left open", "f(x", false},
		{"closed twice", "f(x))", false},
		{"closed before it opens", ")(", false},
		{"crossed pairs", "([)]", false},
		{"the wrong partner", "(]", false},
		{"one left open inside", "{[()]", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := balanced(c.s); got != c.want {
				t.Errorf("balanced(%q) = %v, want %v", c.s, got, c.want)
			}
		})
	}
}
