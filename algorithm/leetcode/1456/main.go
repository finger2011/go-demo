package main

import "fmt"

func main() {
	s := "zpuerktejfp"
	k := 3
	fmt.Println("ans:", maxVowels2(s, k))
}

func isVowel(ch byte) bool {
	if ch == 'a' || ch == 'e' || ch == 'i' || ch == 'o' || ch == 'u' {
		return true
	}
	return false
}

func maxVowels(s string, k int) int {
	var ans int
	n := len(s)
	for i := range k {
		if isVowel(s[i]) {
			ans++
		}
	}
	cnt := ans
	for i := k; i < n; i++ {
		if isVowel(s[i-k]) {
			cnt--
		}
		if isVowel(s[i]) {
			cnt++
		}
		ans = max(ans, cnt)
	}

	return ans
}

func maxVowels2(s string, k int) int {
	// 长度 26，对应 a-z，元音位置为 Y
	isVowel := "YNNNYNNNYNNNNNYNNNNNYNNNNN" // a e i o u

	cnt := 0
	for i := range k {
		if isVowel[s[i]-'a'] == 'Y' {
			cnt++
		}
	}
	ans := cnt

	for i := k; i < len(s); i++ {
		if isVowel[s[i]-'a'] == 'Y' {
			cnt++
		}
		if isVowel[s[i-k]-'a'] == 'Y' {
			cnt--
		}
		ans = max(ans, cnt)
	}
	return ans
}
