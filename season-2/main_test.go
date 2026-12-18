package main

import (
	"fmt"
	"testing"
)

// With the tilde, Sum takes our own types and gives the same type back.
func TestSumKeepsTheType(t *testing.T) {
	total := Sum([]Cents{1200, 450})
	if got := fmt.Sprintf("%v %T", total, total); got != "1650 main.Cents" {
		t.Errorf("Sum(prices) = %q", got)
	}
	weight := Sum([]Grams{250, 180.5})
	if got := fmt.Sprintf("%v %T", weight, weight); got != "430.5 main.Grams" {
		t.Errorf("Sum(portions) = %q", got)
	}
	if got := Sum([]int64{1200, 450}); got != 1650 {
		t.Errorf("Sum(bills) = %d", got)
	}
}

func TestDouble(t *testing.T) {
	d := Double(Cents(450))
	if got := fmt.Sprintf("%v %T", d, d); got != "900 main.Cents" {
		t.Errorf("Double = %q", got)
	}
}

// Tip is built on Cents, but its underlying type is still int64, so it fits ~int64 too.
type Tip Cents

func TestTypeBuiltOnCents(t *testing.T) {
	tips := Sum([]Tip{200, 150})
	if got := fmt.Sprintf("%v %T", tips, tips); got != "350 main.Tip" {
		t.Errorf("Sum(tips) = %q", got)
	}
}
