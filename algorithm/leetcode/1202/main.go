package main

import (
	"fmt"
	"slices"
)

func main() {
	s := "dcab"
	pairs := [][]int{{0, 3}, {1, 2}, {0, 2}}
	fmt.Println("ans:", smallestStringWithSwaps(s, pairs))
}

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)
	nums := make([][]int, n)
	for _, p := range pairs {
		nums[p[0]] = append(nums[p[0]], p[1])
		nums[p[1]] = append(nums[p[1]], p[0])
	}
	vis := make([]bool, n)
	idx := []int{}
	var dfs func(x int)
	dfs = func(x int) {
		vis[x] = true
		idx = append(idx, x)
		for _, y := range nums[x] {
			if !vis[y] {
				dfs(y)
			}
		}
	}

	ans := make([]byte, n)
	for x, b := range vis {
		if b {
			continue
		}
		idx = idx[:0]
		dfs(x)
		slices.Sort(idx)
		tmp := make([]byte, len(idx))
		for i, j := range idx {
			tmp[i] = s[j]
		}
		slices.Sort(tmp)
		for i, ch := range tmp {
			ans[idx[i]] = ch
		}
	}

	return string(ans)
}
