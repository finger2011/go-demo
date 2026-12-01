package main

func main() {

}

func nthUglyNumber(n, a, b, c int) int {
	// 避免在二分过程中反复计算 lcm
	lcmAB := lcm(a, b)
	lcmAC := lcm(a, c)
	lcmBC := lcm(b, c)
	lcmABC := lcm(lcmAB, c)

	check := func(x int) bool {
		// 用容斥原理计算 <= x 的丑数个数
		return x/a+x/b+x/c-x/lcmAB-x/lcmAC-x/lcmBC+x/lcmABC >= n
	}

	left := 0
	right := min(min(a, b, c)*n, 2e9)
	for left+1 < right {
		mid := left + (right-left)/2
		if check(mid) {
			right = mid
		} else {
			left = mid
		}
	}
	return right
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}

func lcm(a, b int) int {
	return a / gcd(a, b) * b
}
