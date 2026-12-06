package main

import "fmt"

// twoSum finds files i < j whose sizes add up to target.
func twoSum(sizes []int, target int) (int, int, bool) {
	seen := map[int]int{} // a size, and where it was
	for j, size := range sizes {
		if i, ok := seen[target-size]; ok {
			return i, j, true
		}
		seen[size] = j
	}
	return 0, 0, false
}

func main() {
	fmt.Println(twoSum([]int{120, 450, 380, 150, 90}, 600))
}
