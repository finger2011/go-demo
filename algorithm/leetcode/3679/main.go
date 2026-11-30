package main

import "fmt"

func main() {
	arrivals := []int{9, 2, 5, 2, 10, 9, 8, 7}
	w := 5
	m := 1
	fmt.Println("ans:", minArrivalsToDiscard(arrivals, w, m))
}

func minArrivalsToDiscard(arrivals []int, w int, m int) int {
	var ans int
	arrMap := make(map[int]int, len(arrivals))
	for i, arr := range arrivals {
		arrMap[arr]++
		if arrMap[arr] > m {
			// 必须被丢弃
			ans++
			arrMap[arr]--
			// 防止后续重复计算
			arrivals[i] = 0
		}
		if i >= w-1 {
			arrMap[arrivals[i-w+1]]--
		}
	}

	return ans
}
