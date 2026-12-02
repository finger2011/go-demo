package main

import "fmt"

func main() {
	n := 6
	edges := [][]int{{0, 1}, {0, 2}, {2, 5}, {3, 4}, {4, 2}}
	fmt.Println("ans:", findSmallestSetOfVertices(n, edges))
}

func findSmallestSetOfVertices(n int, edges [][]int) []int {
	indeg := make([]int, n)
	for _, edge := range edges {
		indeg[edge[1]]++
	}
	ans := []int{}
	for i, deg := range indeg {
		if deg == 0 {
			ans = append(ans, i)
		}
	}
	return ans
}
