package main

import "fmt"

func main() {
	s := "abcacbd"
	fmt.Println("ans:", firstMatchingIndex(s))
}

func firstMatchingIndex(s string) int {
	left, right := 0, len(s)-1
	for left <= right {
		if s[left] == s[right] {
			return left
		}
		left++
		right--
	}
	return -1
}
