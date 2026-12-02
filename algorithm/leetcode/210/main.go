package main

import "fmt"

func main() {
	numCourses := 4
	prerequisites := [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}
	fmt.Println("ans:", findOrder(numCourses, prerequisites))
}

func findOrder(numCourses int, prerequisites [][]int) []int {
	g := make([][]int, numCourses)
	inDeg := make([]int, numCourses)
	for _, pre := range prerequisites {
		g[pre[1]] = append(g[pre[1]], pre[0])
		inDeg[pre[0]]++
	}
	order := make([]int, 0, numCourses)
	ans := order
	for i, d := range inDeg {
		if d == 0 {
			order = append(order, i)
		}
	}
	for len(order) > 0 {
		course := order[0]
		order = order[1:]
		for _, c := range g[course] {
			inDeg[c]--
			if inDeg[c] == 0 {
				order = append(order, c)
			}
		}
	}
	if cap(order) > 0 {
		return []int{}
	}
	return ans[:numCourses]
}
