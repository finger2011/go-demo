package main

import (
	"fmt"
	"sort"
)

func main() {
	// matrix := [][]int{{7, 7}, {7, 7}}
	// matrix := [][]int{{20, -21, 14}, {-19, 4, 19}, {22, -47, 24}, {-19, 4, 19}}
	matrix := [][]int{{-37, -50, -3, 44}, {-37, 46, 13, -32}, {47, -42, -3, -40}, {-17, -22, -39, 24}}
	fmt.Println("ans:", matrixRankTransform(matrix))
}

func matrixRankTransform(matrix [][]int) [][]int {
	m, n := len(matrix), len(matrix[0])
	N := m * n
	fa := make([]int, N)
	for i := range fa {
		fa[i] = i
	}

	var find func(x int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}
	var union func(from, to int)
	union = func(from, to int) {
		x, y := find(from), find(to)
		if x != y {
			fa[x] = y
		}
	}
	// 行同值合并
	for i := range m {
		type cell struct{ j, v int }
		row := make([]cell, n)
		for j := 0; j < n; j++ {
			row[j] = cell{j, matrix[i][j]}
		}
		sort.Slice(row, func(a, b int) bool { return row[a].v < row[b].v })
		for k := 1; k < n; k++ {
			if row[k].v == row[k-1].v {
				union(i*n+row[k].j, i*n+row[k-1].j)
			}
		}
	}
	for j := range n {
		type cell struct{ i, v int }
		col := make([]cell, m)
		for i := range m {
			col[i] = cell{i, matrix[i][j]}
		}
		sort.Slice(col, func(a, b int) bool { return col[a].v < col[b].v })
		for k := 1; k < m; k++ {
			if col[k].v == col[k-1].v {
				union(col[k].i*n+j, col[k-1].i*n+j)
			}
		}
	}

	// 拓扑建立
	g := make([][]int, N)
	inDeg := make([]int, N)
	addEdge := func(u, v int) {
		x, y := find(u), find(v)
		if x == y {
			return
		}
		g[x] = append(g[x], y)
		inDeg[y]++
	}
	for i := range m {
		type cell struct{ j, v int }
		row := make([]cell, n)
		for j := range n {
			row[j] = cell{j, matrix[i][j]}
		}
		sort.Slice(row, func(a, b int) bool { return row[a].v < row[b].v })
		for k := 1; k < n; k++ {
			if row[k].v != row[k-1].v {
				addEdge(i*n+row[k-1].j, i*n+row[k].j)
			}
		}
	}
	for j := range n {
		type cell struct{ i, v int }
		col := make([]cell, m)
		for i := range m {
			col[i] = cell{i, matrix[i][j]}
		}
		sort.Slice(col, func(a, b int) bool { return col[a].v < col[b].v })
		for k := 1; k < m; k++ {
			if col[k].v != col[k-1].v {
				addEdge(col[k-1].i*n+j, col[k].i*n+j)
			}
		}
	}
	// 拓扑排序
	rank := make([]int, N)
	q := make([]int, 0, N)
	for i := range N {
		if find(i) == i && inDeg[i] == 0 {
			rank[i] = 1
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		for _, v := range g[u] {
			rank[v] = max(rank[v], rank[u]+1)
			inDeg[v]--
			if inDeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	ans := make([][]int, m)
	for i := range ans {
		ans[i] = make([]int, n)
		for j := range n {
			ans[i][j] = rank[find(i*n+j)]
		}
	}
	return ans
}
