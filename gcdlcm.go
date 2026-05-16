package main

import (
	"errors"
)

func abs64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

func gcd(a, b int64) int64 {
	a = abs64(a)
	b = abs64(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcmPair(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	divisor := gcd(a, b)
	return (abs64(a) / divisor) * abs64(b), nil
}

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
