package main

import "testing"

func TestSum(t *testing.T) {
	if got := Sum([]int{3, 5, 2}); got != 10 {
		t.Errorf("Sum(plates) = %d, want 10", got)
	}
	if got := Sum([]float64{2.5, 4.25}); got != 6.75 {
		t.Errorf("Sum(tips) = %v, want 6.75", got)
	}
}

// Average keeps the caller's type: for int it divides as int, so 10 / 3 is 3.
func TestAverage(t *testing.T) {
	if got := Average([]int{3, 5, 2}); got != 3 {
		t.Errorf("Average(plates) = %d, want 3", got)
	}
	if got := Average([]float64{2.5, 4.25}); got != 3.375 {
		t.Errorf("Average(tips) = %v, want 3.375", got)
	}
}

// The constants 10 and 100 become a T, whatever T is.
func TestServiceCharge(t *testing.T) {
	if got := ServiceCharge(2550); got != 255 {
		t.Errorf("ServiceCharge(2550) = %d, want 255", got)
	}
	if got := ServiceCharge(2555); got != 255 {
		t.Errorf("ServiceCharge(2555) = %d, want 255 (int division rounds down)", got)
	}
	if got := ServiceCharge(25.5); got != 2.55 {
		t.Errorf("ServiceCharge(25.5) = %v, want 2.55", got)
	}
}
