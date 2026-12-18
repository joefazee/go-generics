package main

import (
	"fmt"
	"testing"
)

func TestMax(t *testing.T) {
	if got := Max(3, 7); got != 7 {
		t.Errorf("Max(3, 7) = %d", got)
	}
	if got := Max(12.5, 9.75); got != 12.5 {
		t.Errorf("Max(12.5, 9.75) = %v", got)
	}
}

func TestSaveIsPerType(t *testing.T) {
	var items []Saver = []Saver{Order{Table: 4}, Dish{Name: "Tiramisu"}}
	want := []string{"table 4: sent to the kitchen printer", "Tiramisu: written to the menu file"}
	for i, item := range items {
		if got := item.Save(); got != want[i] {
			t.Errorf("Save() = %q, want %q", got, want[i])
		}
	}
}

// Describe takes the interface: no brackets needed, same result.
func TestDescribe(t *testing.T) {
	if got := Describe(Order{Table: 7, Dishes: []string{"pasta", "tiramisu"}}); got != "order: table 7, 2 dishes" {
		t.Errorf("Describe = %q", got)
	}
}

// Filter hands the caller their own type back.
func TestFilterKeepsTheType(t *testing.T) {
	orders := []Order{{Table: 4, Dishes: []string{"soup"}}, {Table: 7, Dishes: []string{"pasta", "tiramisu"}}}
	big := Filter(orders, func(o Order) bool { return len(o.Dishes) >= 2 })
	if fmt.Sprintf("%T", big) != "[]main.Order" || len(big) != 1 || big[0].Table != 7 {
		t.Errorf("Filter = %T %v", big, big)
	}
}
