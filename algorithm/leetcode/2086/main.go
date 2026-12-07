package main

import (
	"fmt"
	"strings"
)

func main() {
	hamsters := ".H.H."
	fmt.Println("min:", minimumBuckets(hamsters))
}

func minimumBuckets(hamsters string) int {
	var ans int
	n := len(hamsters)
	if n == 1 {
		if hamsters[0] == '.' {
			return 0
		} else {
			return -1
		}
	}
	food := make([]int, n)
	for i, h := range hamsters {
		if h == 'H' {
			switch i {
			case 0:
				if hamsters[i+1] == 'H' {
					return -1
				}
				food[i+1] = 1
			case n - 1:
				if hamsters[i-1] == 'H' {
					return -1
				}
				food[i-1] = 1
			default:
				if hamsters[i+1] == 'H' && hamsters[i-1] == 'H' {
					return -1
				}
				if food[i-1] == 1 {
					continue
				}
				if hamsters[i+1] == '.' {
					food[i+1] = 1
				} else {
					food[i-1] = 1
				}
			}
		}
	}
	for _, f := range food {
		if f == 1 {
			ans++
		}
	}

	return ans
}

// 'H'的个数 - 'H.H'的个数，'HHH'会饿死
func minimumBuckets2(hamsters string) int {
	// 最左最右有2只仓鼠，+H
	if strings.Count("H"+hamsters+"H", "HHH") > 0 {
		return -1
	}
	return strings.Count(hamsters, "H") - strings.Count(hamsters, "H.H")
}

// 优化：保存上个food的地址
func minimumBuckets3(hamsters string) int {
	var ans int
	n := len(hamsters)
	if n == 1 {
		if hamsters[0] == '.' {
			return 0
		} else {
			return -1
		}
	}
	op := -2 // 上个食物的位置,为-2防止第一位就有老鼠的情况
	for i, h := range hamsters {
		if h == 'H' {
			if op == i-1 {
				continue
			}
			if i < n-1 && hamsters[i+1] == '.' {
				//优先右边
				op = i + 1
				ans++
			} else if i > 0 && hamsters[i-1] == '.' {
				// 可以不记录，因为对结果无影响
				// op = i-1
				ans++
			} else {
				// 饿死
				return -1
			}
		}
	}

	return ans
}
