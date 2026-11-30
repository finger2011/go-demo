package main

import (
	"fmt"
	"math"
)

func main() {
	cardPoints := []int{96, 90, 41, 82, 39, 74, 64, 50, 30}
	k := 8
	fmt.Println("ans:", maxScore(cardPoints, k))
	fmt.Println("ans2:", maxScore2(cardPoints, k))
}

// 滑动窗口，剩下的必然是n-k的连续子数组，要最小
func maxScore(cardPoints []int, k int) int {
	var sum, count int
	for _, p := range cardPoints {
		sum += p
	}
	if len(cardPoints) == k {
		return sum
	}
	mk := len(cardPoints) - k
	ans := math.MaxInt
	for i, p := range cardPoints {
		count += p
		if i < mk-1 {
			continue
		}
		ans = min(ans, count)
		count -= cardPoints[i-mk+1]
	}
	return sum - ans
}

// 所有情况:
// 前n个
// 前n-1, 最后一个
// ...
// 前1个， 最后n-1个
// 最后n个
func maxScore2(cardPoints []int, k int) int {
	var ans, count int
	n := len(cardPoints)
	for _, p := range cardPoints[:k] {
		count += p
	}
	ans = count
	for i := 1; i <= k; i++ {
		count += cardPoints[n-i] - cardPoints[k-i]
		ans = max(ans, count)
	}
	return ans
}
