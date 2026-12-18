package main

import "testing"

func TestCentsString(t *testing.T) {
	for c, want := range map[Cents]string{1650: "$16.50", 5: "$0.05", 1200: "$12.00"} {
		if got := c.String(); got != want {
			t.Errorf("Cents(%d).String() = %q, want %q", int64(c), got, want)
		}
	}
}

func TestReceipt(t *testing.T) {
	if got := Receipt([]Cents{1200, 450}); got != "Total: $16.50" {
		t.Errorf("Receipt = %q", got)
	}
}
