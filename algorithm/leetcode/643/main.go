package main

import (
	"fmt"
	"math"
)

func main() {
	nums := []int{1, 12, -5, -6, 50, 3}
	k := 4
	fmt.Println("ans:", findMaxAverage(nums, k))
}

func findMaxAverage(nums []int, k int) float64 {
	var cnt int
	ans := math.MinInt
	for i, num := range nums {
		cnt += num
		left := i - k + 1
		if left < 0 {
			continue
		}
		ans = max(ans, cnt)
		cnt -= nums[left]
	}
	return float64(ans) / float64(k)
}
