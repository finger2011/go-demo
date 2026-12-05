package main

import "fmt"

func main() {
	words := []string{"wrt", "wrf", "er", "ett", "rftt"}
	// words := []string{"z", "x"}
	// words := []string{"z", "x", "z"}
	// words := []string{"ab", "adc"}
	fmt.Println("ans:", alienOrder(words))
}

func alienOrder(words []string) string {
	g := make(map[byte][]byte, 26)
	inDeg := make(map[byte]int, 26)
	n := len(words)
	num := 0
	for _, word := range words {
		for _, ch := range word {
			if _, ok := inDeg[byte(ch)]; !ok {
				inDeg[byte(ch)] = 0
				num++
			}
		}
	}
	for i := 1; i < n; i++ {
		w1, w2 := words[i-1], words[i]
		op := 0
		isSame := true
		for op < len(w1) && op < len(w2) {
			if w1[op] != w2[op] {
				g[byte(w1[op])] = append(g[byte(w1[op])], byte(w2[op]))
				inDeg[byte(w2[op])]++
				isSame = false
				break
			}
			op++
		}
		if isSame && len(w2) < len(w1) {
			return ""
		}
	}
	ans := []byte{}
	for b, d := range inDeg {
		if d == 0 {
			ans = append(ans, b)
		}
	}
	for i := 0; i < len(ans); i++ {
		for _, ch := range g[ans[i]] {
			inDeg[ch]--
			if inDeg[ch] == 0 {
				ans = append(ans, ch)
			}
		}
	}
	if len(ans) != num {
		return ""
	}
	return string(ans)
}
