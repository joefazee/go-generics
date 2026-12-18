package main

import (
	"reflect"
	"testing"
)

var menu = List[Dish]{{"soup", 450}, {"pasta", 1200}, {"risotto", 1400}}

func TestOldWayAndNewWayAgree(t *testing.T) {
	old := MapList(MapList(menu, price), dollars)
	now := menu.Map(price).Map(dollars)
	want := List[string]{"$4.50", "$12.00", "$14.00"}
	if !reflect.DeepEqual(old, want) || !reflect.DeepEqual(now, want) {
		t.Fatalf("old = %v, now = %v", old, now)
	}
}

// Writing the type argument by hand gives the same method as inference.
func TestExplicitInstantiation(t *testing.T) {
	a := menu.Map[Cents](price)
	b := menu.Map(price)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("%v != %v", a, b)
	}
}

// A method expression is a plain function that takes the receiver first.
func TestMethodExpression(t *testing.T) {
	toNames := List[Dish].Map[string]
	got := toNames(menu, func(d Dish) string { return d.Name })
	if !reflect.DeepEqual(got, List[string]{"soup", "pasta", "risotto"}) {
		t.Fatalf("got %v", got)
	}
	if typ := reflect.TypeOf(toNames); typ.NumIn() != 2 || typ.In(0) != reflect.TypeOf(menu) {
		t.Fatalf("toNames has type %v", typ)
	}
}
