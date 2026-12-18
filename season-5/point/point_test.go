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

func TestSlotWantsExactlyOne(t *testing.T) {
	cash := func(total int) string { return "cash" }
	payment := point.Slot(point.NewSet(), "orders.payment", cash)

	pay, err := payment.Fold()
	if err != nil || pay(100) != "cash" {
		t.Fatalf("no providers: got %v, want the fallback", err)
	}

	payment.Add("card", func(total int) string { return "card" })
	pay, err = payment.Fold()
	if err != nil || pay(100) != "card" {
		t.Fatalf("one provider: got %v, want card", err)
	}

	payment.Add("wallet", func(total int) string { return "wallet" })
	if _, err := payment.Fold(); err == nil {
		t.Fatal("two providers: want an error")
	}
}
