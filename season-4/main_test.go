package main

import "testing"

// Every instantiation of Point is a Declared.
var (
	_ Declared = (*Point[OrderPlaced])(nil)
	_ Declared = (*Point[TableSeated])(nil)
)

func TestFindGetsTheSamePointBackWithItsType(t *testing.T) {
	set := new(Set)
	placed := Declare[OrderPlaced](set, "order.placed")
	seated := Declare[TableSeated](set, "table.seated")

	if got, ok := Find[OrderPlaced](set, "order.placed"); !ok || got != placed {
		t.Fatalf("Find[OrderPlaced] = %v, %v", got, ok)
	}
	if got, ok := Find[TableSeated](set, "table.seated"); !ok || got != seated {
		t.Fatalf("Find[TableSeated] = %v, %v", got, ok)
	}
}

func TestFindRefusesTheWrongTypeOrName(t *testing.T) {
	set := new(Set)
	Declare[OrderPlaced](set, "order.placed")

	if got, ok := Find[TableSeated](set, "order.placed"); ok || got != nil {
		t.Fatalf("wrong type found: %v, %v", got, ok)
	}
	if got, ok := Find[OrderPlaced](set, "order.cancelled"); ok || got != nil {
		t.Fatalf("wrong name found: %v, %v", got, ok)
	}
}

func TestSetKeepsEveryPointInOrder(t *testing.T) {
	set := new(Set)
	Declare[OrderPlaced](set, "order.placed")
	Declare[TableSeated](set, "table.seated")
	if len(set.points) != 2 || set.points[0].Name() != "order.placed" || set.points[1].Name() != "table.seated" {
		t.Fatalf("points = %v", set.points)
	}
}
