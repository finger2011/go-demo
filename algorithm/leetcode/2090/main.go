package main

import "fmt"

func main() {
	nums := []int{7, 4, 3, 9, 1, 8, 5, 2, 6}
	k := 3
	fmt.Println("ans:", getAverages(nums, k))
}

func getAverages(nums []int, k int) []int {
	if k == 0 {
		return nums
	}
	n := len(nums)
	ans := make([]int, n)
	for i := range ans {
		ans[i] = -1
	}
	if n < k {
		return ans
	}
	avg := k*2 + 1
	count := 0
	for i, num := range nums {
		count += num
		if i < k*2 {
			continue
		}
		ans[i-k] = count / avg
		count -= nums[i-k*2]
	}

	return ans
}
