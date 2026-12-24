package integers

func EqualHalves(n int64) bool {
	s := digits(n, 10)
	return len(s) == 6 &&
		s[0]+s[1]+s[2] == s[3]+s[4]+s[5]
}

func OctalPalindrome(n int64) bool {
	s := digits(n, 8)
	return len(s) == 4 && s[0] == s[3] && s[1] == s[2]
}

type DigitSums struct{ Even, Odd int }

// A negative sum indicates an invalid digit count.
func EvenOddSums(n int64) DigitSums {
	s := digits(n, 10)
	if len(s) != 8 {
		return DigitSums{-1, -1}
	}
	var sums DigitSums
	for _, c := range s {
		d := int(c - '0')
		if d%2 == 0 {
			sums.Even += d
		} else {
			sums.Odd += d
		}
	}
	return sums
}
