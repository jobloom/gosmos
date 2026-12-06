package main

import "testing"

func TestGCD(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{"the notebook's example", 1071, 462, 21},
		{"the other way around", 462, 1071, 21},
		{"a shared 15", 30, 45, 15},
		{"nothing in common", 17, 5, 1},
		{"one divides the other", 12, 36, 12},
		{"the same number twice", 7, 7, 7},
		{"the second is 0", 12, 0, 12},
		{"the first is 0", 0, 12, 12},
		{"both are 0", 0, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := gcd(c.a, c.b); got != c.want {
				t.Errorf("gcd(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
			}
		})
	}
}
