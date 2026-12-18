package main

import "testing"

// MemStore implements Store: checked at compile time.
var _ Store[string, Dish] = (*MemStore[string, Dish])(nil)

func TestMemStoreBehindTheInterface(t *testing.T) {
	var menu Store[string, Dish] = NewMemStore[string, Dish]()
	menu.Put("soup", Dish{Name: "soup", Price: 450})
	if d, ok := menu.Get("soup"); !ok || d.Price != 450 {
		t.Fatalf("Get(soup) = %v, %v", d, ok)
	}
	if d, ok := menu.Get("pizza"); ok || d != (Dish{}) {
		t.Fatalf("Get(pizza) = %v, %v", d, ok)
	}
}

// Preload returns the caller's own type, so MemStore-only methods stay reachable.
func TestPreloadKeepsTheConcreteType(t *testing.T) {
	store := Preload(NewMemStore[string, Dish](), map[string]Dish{
		"pasta":   {Name: "pasta", Price: 1200},
		"risotto": {Name: "risotto", Price: 1400},
	})
	var concrete *MemStore[string, Dish] = store // compiles only if S is *MemStore[string, Dish]
	if concrete.Len() != 2 {
		t.Fatalf("Len = %d", concrete.Len())
	}
}

func TestSumAllWithSelfReferentialConstraint(t *testing.T) {
	if got := SumAll(Cents(450), 1200, 1400); got != 3050 {
		t.Fatalf("SumAll = %d", got)
	}
	if got := SumAll(Cents(450)); got != 450 {
		t.Fatalf("SumAll one value = %d", got)
	}
}
