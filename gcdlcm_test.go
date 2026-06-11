package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestGCD(t *testing.T) {
	cases := []struct {
		a    int64
		b    int64
		want int64
	}{
		{12, 18, 6},
		{18, 12, 6},
		{-12, 18, 6},
		{0, 25, 25},
		{0, 0, 0},
	}
	for _, tc := range cases {
		if got := gcd(tc.a, tc.b); got != tc.want {
			t.Fatalf("gcd(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestLCMList(t *testing.T) {
	cases := []struct {
		numbers []int64
		want    int64
	}{
		{[]int64{12, 18, 24}, 72},
		{[]int64{-12, 18}, 36},
		{[]int64{0, 5, 10}, 0},
		{[]int64{7}, 7},
	}
	for _, tc := range cases {
		got, err := lcmList(tc.numbers)
		if err != nil {
			t.Fatalf("lcmList(%v) returned error: %v", tc.numbers, err)
		}
		if got != tc.want {
			t.Fatalf("lcmList(%v) = %d, want %d", tc.numbers, got, tc.want)
		}
	}
}

func TestLCMOverflow(t *testing.T) {
	_, err := lcmPair(maxInt64, maxInt64-2)
	if !errors.Is(err, ErrLCMOverflow) {
		t.Fatalf("lcmPair overflow error = %v, want %v", err, ErrLCMOverflow)
	}
}

func TestParseNumbers(t *testing.T) {
	got, err := parseNumbers([]string{"12", " 18", "24"})
	if err != nil {
		t.Fatalf("parseNumbers returned error: %v", err)
	}
	want := []int64{12, 18, 24}
	if len(got) != len(want) {
		t.Fatalf("parseNumbers length = %d, want %d", len(got), len(want))
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("parseNumbers[%d] = %d, want %d", index, got[index], want[index])
		}
	}
}

func TestRunOutput(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if err := run([]string{"12", "18", "24"}, &stdout, &stderr); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if got, want := stdout.String(), "gcd=6\nlcm=72\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestRunRejectsInvalidInput(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	err := run([]string{"12", "x"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("run returned nil error for invalid input")
	}
	if !strings.Contains(err.Error(), "invalid integer") {
		t.Fatalf("error = %q, want invalid integer", err.Error())
	}
}
