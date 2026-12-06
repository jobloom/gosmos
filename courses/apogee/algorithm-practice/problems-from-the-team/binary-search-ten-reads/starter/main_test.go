package main

import (
	"math/bits"
	"testing"
)

// archive returns a reader for times that counts how often it is called.
func archive(times []int) (aos func(int) int, reads *int) {
	reads = new(int)
	aos = func(i int) int {
		*reads++
		return times[i]
	}
	return aos, reads
}

func TestNextPass(t *testing.T) {
	// Ingrid's archive: 1,000 AOS times in seconds after midnight UTC,
	// sorted, where passes 498 and 499 share one second.
	day := make([]int, 1000)
	for i := range day {
		day[i] = 60 + 86*i
	}
	day[499] = day[498]

	cases := []struct {
		name  string
		times []int
		t     int
		want  int
	}{
		{"before the first pass", day, 0, 0},
		{"at the first AOS", day, 60, 0},
		{"between two passes", day, day[357] + 1, 358},
		{"at an AOS", day, day[640], 640},
		{"two passes, one second", day, day[498], 498},
		{"at the last AOS", day, day[999], 999},
		{"after the last pass", day, 86399, 1000},
		{"one pass, before it", []int{100}, 50, 0},
		{"one pass, after it", []int{100}, 150, 1},
		{"no passes at all", nil, 100, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := len(c.times)
			limit := bits.Len(uint(n)) // 10 for 1,000 passes
			aos, reads := archive(c.times)
			if got := nextPass(n, aos, c.t); got != c.want {
				t.Errorf("nextPass(%d, aos, %d) = %d, want %d", n, c.t, got, c.want)
			}
			if *reads > limit {
				t.Errorf("nextPass(%d, aos, %d) read %d passes, want at most %d",
					n, c.t, *reads, limit)
			}
		})
	}
}
