package main

import (
	"testing"
)

func TestZeroDominatesLCM(t *testing.T) {
	got, err := lcmList([]int64{0, 21, -6})
	if err != nil {
		t.Fatalf("lcmList returned error: %v", err)
	}
	if got != 0 {
		t.Fatalf("lcmList = %d, want 0", got)
	}
}

func TestNegativeGCDList(t *testing.T) {
	got, err := gcdList([]int64{-24, 18, -12})
	if err != nil {
		t.Fatalf("gcdList returned error: %v", err)
	}
	if got != 6 {
		t.Fatalf("gcdList = %d, want 6", got)
	}
}
