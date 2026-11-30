package main

import "fmt"

func main() {
	nums := []int{2, 6, 7, 3, 1, 7}
	m := 3
	k := 4
	fmt.Println("ans:", maxSum(nums, m, k))
}

func maxSum(nums []int, m int, k int) int64 {
	var ans, count int64
	// num -> amount
	numMap := make(map[int]int, len(nums))
	amount := 0
	for i, num := range nums {
		count += int64(num)
		numMap[num]++
		if numMap[num] == 1 {
			amount++
		}
		if i < k-1 {
			continue
		}
		if amount >= m {
			ans = max(ans, count)
		}
		count -= int64(nums[i-k+1])
		if numMap[nums[i-k+1]] == 1 {
			amount--
		}
		numMap[nums[i-k+1]]--
	}
	return ans
}
