package main

import (
	"cmp"
	"reflect"
	"slices"
	"testing"
)

var pie = Dish{Name: "Fish pie", Price: 1450}

func TestATypedVariableInstantiates(t *testing.T) {
	var label func(Dish) string = Ticket
	if got := label(pie); got != "TICKET {Fish pie 1450}" {
		t.Fatalf("label(pie) = %q", got)
	}
}

func TestPassingCompareSortsCents(t *testing.T) {
	prices := []Cents{1450, 650, 700}
	slices.SortFunc(prices, cmp.Compare)
	if !slices.Equal(prices, []Cents{650, 700, 1450}) {
		t.Fatalf("prices = %v", prices)
	}
}

func TestInferenceInsideCompositeLiterals(t *testing.T) {
	// Each of these needed Ticket[Dish] before Go 1.27 (see FACTS.md, proofs/e5-before-127).
	formats := []func(Dish) string{Ticket, Receipt}
	byName := map[string]func(Dish) string{"kitchen": Ticket}
	station := struct{ Format func(Dish) string }{Format: Ticket}
	ch := make(chan func(Dish) string, 1)
	ch <- Ticket

	if typ := reflect.TypeOf(formats[0]).String(); typ != "func(main.Dish) string" {
		t.Fatalf("formats[0] is %s", typ)
	}
	for _, f := range []func(Dish) string{formats[0], byName["kitchen"], station.Format, <-ch} {
		if got := f(pie); got != "TICKET {Fish pie 1450}" {
			t.Fatalf("got %q", got)
		}
	}
	if got := formats[1](pie); got != "Fish pie ... 1450" {
		t.Fatalf("Receipt = %q", got)
	}
}

func TestShout(t *testing.T) {
	if got := Shout(pie); got != "{Fish pie 1450}!" {
		t.Fatalf("Shout = %q", got)
	}
}
