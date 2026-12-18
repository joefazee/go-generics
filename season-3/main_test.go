package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestPushKeepsOrder(t *testing.T) {
	var pass Stack[Order]
	Push(&pass, Order{Table: 4, Dish: "soup"})
	Push(&pass, Order{Table: 7, Dish: "pasta"})
	if len(pass.items) != 2 || pass.items[1].Table != 7 {
		t.Fatalf("items = %v", pass.items)
	}
}

// Each type argument makes its own type.
func TestInstantiationsAreDistinctTypes(t *testing.T) {
	var pass Stack[Order]
	var plates Stack[Plate]
	if reflect.TypeOf(pass) == reflect.TypeOf(plates) {
		t.Fatal("Stack[Order] and Stack[Plate] are the same type")
	}
	if got := reflect.TypeOf(pass).Name(); got != "Stack[kitchen.Order]" {
		t.Fatalf("name = %q", got)
	}
}

// A constructor function gets inference back.
func TestStackOfInfersT(t *testing.T) {
	tips := StackOf(5, 10, 20)
	if got := fmt.Sprintf("%T", tips); got != "*main.Stack[int]" {
		t.Fatalf("got %q", got)
	}
	if len(tips.items) != 3 {
		t.Fatalf("len = %d", len(tips.items))
	}
}
