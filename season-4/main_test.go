package main

import (
	"reflect"
	"slices"
	"testing"
)

var orders = Orders{{Table: 1, Bill: 1250}, {Table: 2, Bill: 800}, {Table: 3, Bill: 4300}}

func big(o Order) bool { return o.Bill > 1000 }

func TestFilterGivesBackTheCallersType(t *testing.T) {
	got := Filter(orders, big)
	if typ := reflect.TypeOf(got).String(); typ != "main.Orders" {
		t.Fatalf("Filter returned %s, want main.Orders", typ)
	}
	if got.Total() != 5550 {
		t.Fatalf("Total() = %d, want 5550", got.Total())
	}
}

func TestEIsReadOutOfS(t *testing.T) {
	// Written out in full, or with only S, it is the same function.
	full := Filter[Orders, Order](orders, big)
	partial := Filter[Orders](orders, big)
	inferred := Filter(orders, big)
	if !slices.Equal(full, inferred) || !slices.Equal(partial, inferred) {
		t.Fatal("explicit and inferred instantiations differ")
	}
}

func TestLast(t *testing.T) {
	last, ok := Last(orders)
	if !ok || last.Table != 3 {
		t.Fatalf("Last = %v, %v", last, ok)
	}
	if _, ok := Last(Orders{}); ok {
		t.Fatal("Last of an empty slice said ok")
	}
}

func TestSlicesCloneHasTheSameShape(t *testing.T) {
	c := slices.Clone(orders)
	if typ := reflect.TypeOf(c).String(); typ != "main.Orders" {
		t.Fatalf("slices.Clone returned %s", typ)
	}
}
