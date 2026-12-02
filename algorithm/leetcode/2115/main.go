package main

import "fmt"

func main() {
	recipes := []string{"bread", "sandwich", "burger"}
	ingredients := [][]string{{"yeast", "flour"}, {"bread", "meat"}, {"sandwich", "meat", "bread"}}
	supplies := []string{"yeast", "flour", "meat"}
	fmt.Println("ans:", findAllRecipes(recipes, ingredients, supplies))
}

func findAllRecipes(recipes []string, ingredients [][]string, supplies []string) []string {
	n, m := len(recipes), len(supplies)
	g := make(map[string][]string, n+m)
	inDeg := make(map[string]int, n)
	for i, ingre := range ingredients {
		for _, s := range ingre {
			g[s] = append(g[s], recipes[i])
		}
		inDeg[recipes[i]] += len(ingre)
	}
	var ans []string

	for len(supplies) > 0 {
		rec := supplies[0]
		supplies = supplies[1:]
		for _, res := range g[rec] {
			inDeg[res]--
			if inDeg[res] == 0 {
				supplies = append(supplies, res)
				ans = append(ans, res)
			}
		}
	}
	return ans
}
