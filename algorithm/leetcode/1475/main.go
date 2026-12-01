package main

import (
	"fmt"
	"slices"
)

func main() {
	prices := []int{8, 4, 6, 2, 3}
	// fmt.Println("ans:", finalPrices(prices))
	// fmt.Println("ans:", finalPrices2(prices))
	fmt.Println("ans:", finalPrices3(prices))
}

// 从左到右
func finalPrices(prices []int) []int {
	ans := make([]int, len(prices))
	st := []int{}
	for i, price := range prices {
		ans[i] = price
		for len(st) > 0 && price <= prices[st[len(st)-1]] {
			ans[st[len(st)-1]] = prices[st[len(st)-1]] - price
			st = st[:len(st)-1]
		}
		st = append(st, i)
	}
	return ans
}

// 从左到右，原地
func finalPrices2(prices []int) []int {
	st := []int{}
	for i, price := range prices {
		for len(st) > 0 && price <= prices[st[len(st)-1]] {
			prices[st[len(st)-1]] -= price
			st = st[:len(st)-1]
		}
		st = append(st, i)
	}
	return prices
}

// 从右到左
func finalPrices3(prices []int) []int {
	ans := make([]int, len(prices))
	st := []int{0}
	for i, price := range slices.Backward(prices) {
		for price < st[len(st)-1] {
			st = st[:len(st)-1]
		}
		ans[i] = price - st[len(st)-1]
		st = append(st, price)
	}
	return ans
}
