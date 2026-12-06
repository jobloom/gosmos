package main

import "testing"

func TestTwoSum(t *testing.T) {
	cases := []struct {
		name   string
		sizes  []int
		target int
		i, j   int
		ok     bool
	}{
		{"Furrowlight's files", []int{120, 450, 380, 150, 90}, 600, 1, 3, true},
		{"the first and the last", []int{250, 100, 75, 350}, 600, 0, 3, true},
		{"next to each other", []int{40, 280, 320, 90}, 600, 1, 2, true},
		{"two files the same size", []int{300, 200, 300}, 600, 0, 2, true},
		{"never one file twice", []int{300, 120, 50}, 600, 0, 0, false},
		{"no two fit", []int{100, 200, 250}, 600, 0, 0, false},
		{"one file only", []int{600}, 600, 0, 0, false},
		{"no files", nil, 600, 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			i, j, ok := twoSum(c.sizes, c.target)
			if i != c.i || j != c.j || ok != c.ok {
				t.Errorf("twoSum(%v, %d) = %d, %d, %v; want %d, %d, %v",
					c.sizes, c.target, i, j, ok, c.i, c.j, c.ok)
			}
		})
	}
}
