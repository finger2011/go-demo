package main

import (
	"fmt"
)

func main() {
	customers := []int{1, 0, 1, 2, 1, 1, 7, 5}
	grumpy := []int{0, 1, 0, 1, 0, 1, 0, 1}
	minutes := 3
	fmt.Println("ans:", maxSatisfied(customers, grumpy, minutes))
}

func maxSatisfied(customers []int, grumpy []int, minutes int) int {
	var satis, unSatis, count int

	for i, c := range customers {
		if grumpy[i] == 0 {
			satis += c
		} else {
			count += c
		}
		if i < minutes-1 {
			continue
		}
		unSatis = max(unSatis, count)
		if grumpy[i-minutes+1] == 1 {
			count -= customers[i-minutes+1]
		}
	}
	return satis + unSatis
}
