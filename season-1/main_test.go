package main

import "testing"

// One generic Sum gives each caller its own type back.
func TestSum(t *testing.T) {
	var dishes int = Sum([]int{3, 1, 4})
	if dishes != 8 {
		t.Errorf("Sum(counts) = %d, want 8", dishes)
	}
	var revenue float64 = Sum([]float64{12.5, 9.75, 4.25})
	if revenue != 26.5 {
		t.Errorf("Sum(prices) = %v, want 26.5", revenue)
	}
	if got := Sum([]int(nil)); got != 0 {
		t.Errorf("Sum(nil) = %d, want 0", got)
	}
}
