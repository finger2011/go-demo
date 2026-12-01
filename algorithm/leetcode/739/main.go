package main

import (
	"fmt"
	"slices"
)

func main() {
	temperatures := []int{73, 74, 75, 71, 69, 72, 76, 73}
	fmt.Println("ans:", dailyTemperatures(temperatures))
}

// 从左到右
func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	ans := make([]int, n)
	st := []int{}
	for i, t := range temperatures {
		for len(st) > 0 && t > temperatures[st[len(st)-1]] {
			j := st[len(st)-1]
			st = st[:len(st)-1]
			ans[j] = i - j
		}
		st = append(st, i)
	}
	return ans
}

// 从右到左
func dailyTemperatures2(temperatures []int) []int {
	n := len(temperatures)
	ans := make([]int, n)
	st := []int{}
	for i, t := range slices.Backward(temperatures) {
		for len(st) > 0 && t >= temperatures[st[len(st)-1]] {
			st = st[:len(st)-1]
		}
		if len(st) > 0 {
			ans[i] = st[len(st)-1] - i
		}
		st = append(st, i)
	}
	return ans
}
