package main

import "fmt"

func main() {
	coins := []int{1, 0, 0, 0, 0, 1}
	edges := [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}}
	fmt.Println("ans:", collectTheCoins(coins, edges))
}

func collectTheCoins(coins []int, edges [][]int) int {
	n := len(coins)
	g := make([][]int, n)
	inDeg := make([]int, n)
	for _, edge := range edges {
		g[edge[0]] = append(g[edge[0]], edge[1])
		g[edge[1]] = append(g[edge[1]], edge[0])
		inDeg[edge[0]]++
		inDeg[edge[1]]++
	}
	q := []int{}
	leftEdges := n - 1
	// 去掉没有金币的叶子节点
	for i, d := range inDeg {
		if d == 1 && coins[i] == 0 {
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		l := q[0]
		q = q[1:]
		leftEdges--
		for _, x := range g[l] {
			inDeg[x]--
			if inDeg[x] == 1 && coins[x] == 0 {
				q = append(q, x)
			}
		}
	}
	// 有金币的叶子节点
	for i, d := range inDeg {
		if d == 1 && coins[i] > 0 {
			q = append(q, i)
		}
	}
	leftEdges -= len(q)
	for _, x := range q {
		for _, y := range g[x] {
			inDeg[y]--
			if inDeg[y] == 1 {
				leftEdges--
			}
		}
	}
	return max(0, leftEdges*2)
}
