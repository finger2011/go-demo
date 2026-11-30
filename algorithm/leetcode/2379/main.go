package main

import (
	"fmt"
	"math"
)

func main() {
	blocks := "WBBWWBBWBW"
	k := 7
	fmt.Println("ans:", minimumRecolors(blocks, k))
}

func minimumRecolors(blocks string, k int) int {
	countB, countW := 0, 0
	ans := math.MaxInt
	for i, b := range blocks {
		if b == 'W' {
			countW++
		} else {
			countB++
		}
		if i < k-1 {
			continue
		}
		ans = min(ans, countW)
		if blocks[i-k+1] == 'W' {
			countW--
		} else {
			countB--
		}
	}
	return ans
}
