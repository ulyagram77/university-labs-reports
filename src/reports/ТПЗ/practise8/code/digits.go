package integers

import (
	"strconv"
	"strings"
)

func digits(n int64, base int) string {
	return strings.TrimPrefix(strconv.FormatInt(n, base), "-")
}

func DigitSum(n int64) int {
	sum := 0
	for _, d := range digits(n, 10) {
		sum += int(d - '0')
	}
	return sum
}

func MaxDigit(n int64) int {
	largest := 0
	for _, d := range digits(n, 10) {
		largest = max(largest, int(d-'0'))
	}
	return largest
}

// Positions start at 1 on the left.
func MinPositions(n int64) []int {
	s := digits(n, 10)
	smallest := s[0]
	var positions []int
	for i := 0; i < len(s); i++ {
		if s[i] < smallest {
			smallest = s[i]
			positions = positions[:0]
		}
		if s[i] == smallest {
			positions = append(positions, i+1)
		}
	}
	return positions
}
