package main

import (
	"slices"
	"testing"
)

func TestNamedConstraints(t *testing.T) {
	prices := []Cents{1200, 450, 800}
	if got := Sum(prices); got != 2450 {
		t.Errorf("Sum(prices) = %d", got)
	}
	if got := Largest(prices); got != 1200 {
		t.Errorf("Largest(prices) = %d", got)
	}
	if got := Leftover(10, 3); got != 1 {
		t.Errorf("Leftover(10, 3) = %d", got)
	}
	// cmp.Ordered includes ~string: strings compare in byte order, so suya is the largest.
	if got := Largest([]string{"jollof", "suya", "egusi"}); got != "suya" {
		t.Errorf("Largest(dishes) = %q", got)
	}
	// Number embeds Integer and Float, so float32 is in it too.
	if got := Sum([]float32{1.5, 2}); got != 3.5 {
		t.Errorf("Sum(float32) = %v", got)
	}
}

// The standard library already has these: the built-in max (Go 1.21) and slices.Max.
func TestStandardLibraryAgrees(t *testing.T) {
	prices := []Cents{1200, 450, 800}
	if a, b := slices.Max(prices), Largest(prices); a != b {
		t.Errorf("slices.Max = %d, Largest = %d", a, b)
	}
	if got := max(Cents(1200), 450, 800); got != 1200 {
		t.Errorf("max = %d", got)
	}
}
