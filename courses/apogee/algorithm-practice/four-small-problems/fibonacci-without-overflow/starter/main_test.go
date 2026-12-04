package main

import "testing"

func TestFibonacci(t *testing.T) {
	cases := []struct {
		name string
		n    int
		want uint64
		ok   bool
	}{
		{name: "n=-1", n: -1, want: 0, ok: false},
		{name: "n=0", n: 0, want: 0, ok: true},
		{name: "n=1", n: 1, want: 1, ok: true},
		{name: "n=2", n: 2, want: 1, ok: true},
		{name: "n=3", n: 3, want: 2, ok: true},
		{name: "n=10", n: 10, want: 55, ok: true},
		{name: "n=50", n: 50, want: 12586269025, ok: true},
		{name: "n=92", n: 92, want: 7540113804746346429, ok: true},
		{name: "n=93", n: 93, want: 12200160415121876738, ok: true},
		{name: "n=94", n: 94, want: 0, ok: false},
		{name: "n=1000000000", n: 1000000000, want: 0, ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Fibonacci(tc.n)
			if got != tc.want || ok != tc.ok {
				t.Errorf("Fibonacci(%d) = (%d, %v), want (%d, %v)", tc.n, got, ok, tc.want, tc.ok)
			}
		})
	}
}
