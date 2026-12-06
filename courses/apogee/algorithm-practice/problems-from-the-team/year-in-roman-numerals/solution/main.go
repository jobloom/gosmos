package main

import (
	"fmt"
	"strings"
)

// numerals pairs Roman values with their symbols, largest first.
var numerals = []struct {
	value  int
	symbol string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

// roman writes year in Roman numerals, for years from 1 to 3999.
func roman(year int) (string, error) {
	if year < 1 || year > 3999 {
		return "", fmt.Errorf("roman: no numeral for %d", year)
	}
	var b strings.Builder
	for _, n := range numerals {
		for year >= n.value {
			b.WriteString(n.symbol)
			year -= n.value
		}
	}
	return b.String(), nil
}

func main() {
	fmt.Println(roman(2023))
	fmt.Println(roman(2029))
}
