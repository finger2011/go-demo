package main

import "fmt"

func main() {
	arr := []int{2, 2, 2, 2, 5, 5, 5, 8}
	k := 3
	threshold := 4
	fmt.Println("ans:", numOfSubarrays(arr, k, threshold))
}

func numOfSubarrays(arr []int, k int, threshold int) int {
	var ans, count int
	amount := threshold * k

	for i, num := range arr {
		count += num
		if i < k-1 {
			continue
		}
		if count >= amount {
			ans++
		}
		count -= arr[i-k+1]
	}
	return ans
}
