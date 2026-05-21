package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = "usage: gcdlcm <int> [<int> ...]"

func parseNumbers(args []string) ([]int64, error) {
	if len(args) == 0 {
		return nil, errors.New("provide at least one integer")
	}
	numbers := make([]int64, 0, len(args))
	for _, raw := range args {
		trimmed := strings.TrimSpace(raw)
		value, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q", raw)
		}
		numbers = append(numbers, value)
	}
	return numbers, nil
}

func formatResult(g, l int64) string {
	return fmt.Sprintf("gcd=%d\nlcm=%d\n", g, l)
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return errors.New("missing integers")
	}
	numbers, err := parseNumbers(args)
	if err != nil {
		return err
	}
	g, l, err := compute(numbers)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, formatResult(g, l))
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
