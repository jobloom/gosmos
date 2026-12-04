package main

import "fmt"

// FizzBuzz labels the integers from 1 through n in order.
func FizzBuzz(n int) []string {
	var labels []string
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			labels = append(labels, "FizzBuzz")
		case i%3 == 0:
			labels = append(labels, "Fizz")
		case i%5 == 0:
			labels = append(labels, "Buzz")
		default:
			labels = append(labels, fmt.Sprint(i))
		}
	}
	return labels
}

func main() {
	fmt.Println(FizzBuzz(15))
}
