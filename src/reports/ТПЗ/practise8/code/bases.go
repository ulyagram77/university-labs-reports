package integers

// HexLetters returns -1 unless n has ten decimal digits.
func HexLetters(n int64) int {
	if len(digits(n, 10)) != 10 {
		return -1
	}
	count := 0
	for _, c := range digits(n, 16) {
		if c >= 'a' && c <= 'f' {
			count++
		}
	}
	return count
}

type Transitions struct{ ZeroOne, OneZero int }

func BinaryPairs(n int64) Transitions {
	s := digits(n, 2)
	var pairs Transitions
	for i := 1; i < len(s); i++ {
		switch s[i-1 : i+1] {
		case "01":
			pairs.ZeroOne++
		case "10":
			pairs.OneZero++
		}
	}
	return pairs
}
