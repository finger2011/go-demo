package main

import "fmt"

func main() {
	graph := [][]int{{1, 2}, {2, 3}, {5}, {0}, {5}, {}, {}}
	fmt.Println("ans:", eventualSafeNodes(graph))
}

func eventualSafeNodes(graph [][]int) []int {
	n := len(graph)
	g := make([][]int, n)
	inDeg := make([]int, n)
	for i, gra := range graph {
		for _, j := range gra {
			g[j] = append(g[j], i)
		}
		inDeg[i] = len(gra)
	}
	q := []int{}
	for i, d := range inDeg {
		if d == 0 {
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		s := q[0]
		q = q[1:]
		for _, x := range g[s] {
			inDeg[x]--
			if inDeg[x] == 0 {
				q = append(q, x)
			}
		}
	}
	ans := []int{}
	for i, d := range inDeg {
		if d == 0 {
			ans = append(ans, i)
		}
	}
	return ans
}
