package main

import "fmt"

func main() {
	// 35
	nums := []int{13, 3, 15, 7, 12, 17, 5, 19, 16, 15}
	k := 2
	fmt.Println("ans:", maximumSubarraySum(nums, k))
}

func maximumSubarraySum(nums []int, k int) int64 {
	var ans, count int64
	numMap := make(map[int]int, k)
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
		if amount == k {
			ans = max(ans, count)
		}

		count -= int64(nums[i-k+1])
		if numMap[nums[i-k+1]] == 1 {
			amount--
			delete(numMap, nums[i-k+1])
		} else {
			numMap[nums[i-k+1]]--
		}
	}
	return ans
}
