package main

import "fmt"

func main() {
	s := "zabc"
	fmt.Println("ans:", resultingString(s))
}

func resultingString(s string) string {
	st := []byte{}
	for _, ch := range s {

		if len(st) > 0 && isContinue(byte(ch), st[len(st)-1]) {
			st = st[:len(st)-1]
		} else {
			st = append(st, byte(ch))
		}
	}
	return string(st)
}

func isContinue(x, y byte) bool {
	op := abs(int(x) - int(y))
	return op == 1 || op == 25
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
