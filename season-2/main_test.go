package main

import (
	"testing"
	"unsafe"
)

// Total gives the same answer for dishes, drinks and a mixed order.
func TestTotal(t *testing.T) {
	dishes := []Dish{{"jollof", 1200}, {"suya", 800}}
	drinks := []Drink{{"zobo", 500, 100}, {"chapman", 700, 100}}
	if got := Total(dishes); got != 2000 {
		t.Errorf("Total(dishes) = %d, want 2000", got)
	}
	if got := Total(drinks); got != 1400 {
		t.Errorf("Total(drinks) = %d, want 1400", got)
	}
	if got := Total([]Priced{dishes[0], drinks[0]}); got != 1800 {
		t.Errorf("Total(order) = %d, want 1800", got)
	}
}

// A Dish and a Priced are not the same size, so a []Dish cannot be read as a []Priced.
func TestSizes(t *testing.T) {
	var p Priced = Dish{}
	if a, b := unsafe.Sizeof(Dish{}), unsafe.Sizeof(p); a == b {
		t.Errorf("Dish and Priced are both %d bytes", a)
	} else {
		t.Logf("Dish: %d bytes, Priced: %d bytes", a, b)
	}
}
