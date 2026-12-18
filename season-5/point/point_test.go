package point_test

import (
	"testing"

	"kitchen/point"
)

func TestProvidePicksByName(t *testing.T) {
	printers := point.Provide[func(table int) string](point.NewSet(), "tickets.printers")
	printers.Add("kitchen", func(table int) string { return "kitchen ticket" })
	printers.Add("receipt", func(table int) string { return "receipt" })

	receipt, ok := printers.Pick("receipt")
	if !ok || receipt(4) != "receipt" {
		t.Fatalf("Pick(receipt) = %v", ok)
	}
	if _, ok := printers.Pick("bar"); ok {
		t.Fatal("found a bar printer nobody added")
	}
}
