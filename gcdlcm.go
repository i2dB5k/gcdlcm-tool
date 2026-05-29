package main

import (
	"errors"
)

const maxInt64 = int64(1<<63 - 1)

var ErrLCMOverflow = errors.New("lcm overflow")

func abs64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

// gcd returns the non-negative greatest common divisor of a and b.
func gcd(a, b int64) int64 {
	a = abs64(a)
	b = abs64(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// lcmPair returns the least common multiple of a and b.
func lcmPair(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	divisor := gcd(a, b)
	left := abs64(a) / divisor
	right := abs64(b)
	if left > maxInt64/right {
		return 0, ErrLCMOverflow
	}
	return left * right, nil
}

// gcdList reduces a non-empty slice to its greatest common divisor.
func gcdList(numbers []int64) (int64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("empty integer list")
	}
	result := int64(0)
	for _, number := range numbers {
		result = gcd(result, number)
	}
	return result, nil
}

// lcmList reduces a non-empty slice to its least common multiple.
func lcmList(numbers []int64) (int64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("empty integer list")
	}
	result := int64(1)
	for _, number := range numbers {
		next, err := lcmPair(result, number)
		if err != nil {
			return 0, err
		}
		result = next
	}
	return result, nil
}

// compute returns both aggregate values for a non-empty integer list.
func compute(numbers []int64) (int64, int64, error) {
	g, err := gcdList(numbers)
	if err != nil {
		return 0, 0, err
	}
	l, err := lcmList(numbers)
	if err != nil {
		return 0, 0, err
	}
	return g, l, nil
}
