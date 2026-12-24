package numbers

func IsEven(n int) bool {
	return n%2 == 0
}

func Sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}
