package main

import (
	"slices"
	"testing"
)

func TestDistinctWords(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"empty log", "", nil},
		{"whitespace only", " \t\n\u00a0", nil},
		{"one word", "Go", []string{"go"}},
		{"mixed case", "Go go GO", []string{"go"}},
		{"first seen order", "beta alpha beta gamma ALPHA", []string{"beta", "alpha", "gamma"}},
		{"tabs and newlines", "GO\tlog\nGo", []string{"go", "log"}},
		{"Unicode whitespace", "go\u00a0log\u2003GO", []string{"go", "log"}},
		{"Unicode lowercase", "Árbol árbol CAFÉ café", []string{"árbol", "café"}},
		{"punctuation stays", "Go, go GO,", []string{"go,", "go"}},
		{"lowercase is not full case folding", "Straße STRASSE", []string{"straße", "strasse"}},
		{"no Unicode normalization", "é e\u0301", []string{"é", "e\u0301"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DistinctWords(tc.text); !slices.Equal(got, tc.want) {
				t.Errorf("DistinctWords(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}
