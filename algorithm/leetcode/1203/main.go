package main

import "fmt"

func main() {
	n := 8
	m := 2
	group := []int{-1, -1, 1, 0, 0, 1, 0, -1}
	beforeItems := [][]int{{}, {6}, {5}, {6}, {3, 6}, {}, {}, {}}
	fmt.Println("ans:", sortItems(n, m, group, beforeItems))
}

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	itemGroup := make([][]int, m+n)
	for i, g := range group {
		if g == -1 {
			group[i] = m
			g = m
			m++
		}
		itemGroup[g] = append(itemGroup[g], i)
	}
	groupG := make([][]int, m)
	groupInDeg := make([]int, m)
	itemG := make([][]int, n)
	itemInDeg := make([]int, n)
	for i, items := range beforeItems {
		gI := group[i]
		for _, item := range items {
			gItem := group[item]
			if gI == gItem {
				itemG[item] = append(itemG[item], i)
				itemInDeg[i]++
			} else {
				groupG[gItem] = append(groupG[gItem], gI)
				groupInDeg[gI]++
			}
		}
	}
	groups := make([]int, m)
	for i := range groups {
		groups[i] = i
	}
	gTopo := topoSort(groupG, groupInDeg, groups)
	if gTopo == nil {
		return nil
	}
	var ans []int
	for _, gI := range gTopo {
		itemTopo := topoSort(itemG, itemInDeg, itemGroup[gI])
		if itemTopo == nil {
			return nil
		}
		ans = append(ans, itemTopo...)
	}

	return ans
}

func topoSort(g [][]int, inDeg []int, graph []int) []int {
	n := len(graph)
	q := make([]int, 0, n)
	topoOrder := q
	for _, x := range graph {
		if inDeg[x] == 0 { // 节点 x 没有依赖，加入拓扑序
			q = append(q, x)
		}
	}

	for len(q) > 0 {
		x := q[0]
		q = q[1:]
		// 节点 y 依赖节点 x
		for _, y := range g[x] {
			inDeg[y]--
			if inDeg[y] == 0 {
				q = append(q, y)
			}
		}
	}

	if cap(q) > 0 { // 有节点没入队，说明图中有环
		return nil
	}
	return topoOrder[:n]
}
