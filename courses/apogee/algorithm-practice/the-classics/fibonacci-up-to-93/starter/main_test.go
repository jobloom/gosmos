package main

import "testing"

func TestFibonacci(t *testing.T) {
	cases := []struct {
		name string
		n    int
		want uint64
	}{
		{"F(0)", 0, 0},
		{"F(1)", 1, 1},
		{"F(2)", 2, 1},
		{"F(10)", 10, 55},
		{"F(50)", 50, 12586269025},
		{"F(92)", 92, 7540113804746346429},
		{"F(93), the last that fits", 93, 12200160415121876738},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := fibonacci(c.n)
			if got != c.want || err != nil {
				t.Errorf("fibonacci(%d) = %d, %v; want %d, nil", c.n, got, err, c.want)
			}
		})
	}
}

func TestFibonacciOutOfRange(t *testing.T) {
	cases := []struct {
		name string
		n    int
	}{
		{"F(94), the first that doesn't fit", 94},
		{"F(100)", 100},
		{"a negative n", -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := fibonacci(c.n)
			if got != 0 || err == nil {
				t.Errorf("fibonacci(%d) = %d, %v; want 0 and an error", c.n, got, err)
			}
		})
	}
}
