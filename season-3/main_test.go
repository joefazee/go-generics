package main

import (
	"iter"
	"reflect"
	"testing"
)

// A definition makes a new type; an alias does not.
func TestDefinitionAndAlias(t *testing.T) {
	if reflect.TypeOf(Menu{}) == reflect.TypeOf(map[string]Dish{}) {
		t.Fatal("Menu should be a new type")
	}
	if reflect.TypeOf(Specials{}) != reflect.TypeOf(map[string]Dish{}) {
		t.Fatal("Specials should be map[string]Dish")
	}
	if reflect.TypeOf(Index[Dish]{}) != reflect.TypeOf(Specials{}) {
		t.Fatal("Index[Dish] should be map[string]Dish")
	}
}

// Named[V] is iter.Seq2[string, V]: values move between them with no conversion.
var _ iter.Seq2[string, int] = Named[int](nil)
var _ Named[int] = iter.Seq2[string, int](nil)

func TestInOrderSortsAndStops(t *testing.T) {
	stock := Index[int]{"soup": 12, "pasta": 3, "bread": 20}
	var names []string
	for name := range InOrder(stock) {
		names = append(names, name)
		if len(names) == 2 {
			break
		}
	}
	if !reflect.DeepEqual(names, []string{"bread", "pasta"}) {
		t.Fatalf("names = %v", names)
	}
}

func TestMenuNames(t *testing.T) {
	menu := Menu{"soup": {Name: "soup"}, "pasta": {Name: "pasta"}}
	if got := menu.Names(); !reflect.DeepEqual(got, []string{"pasta", "soup"}) {
		t.Fatalf("Names = %v", got)
	}
}
