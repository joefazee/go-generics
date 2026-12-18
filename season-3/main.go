package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// Menu is a new type.
type Menu map[string]Dish

// Specials is another name for the same type.
type Specials = map[string]Dish

// Names lists the dishes in order.
func (m Menu) Names() []string {
	return slices.Sorted(maps.Keys(m))
}

// Index is another name for a map from names to any V.
type Index[V any] = map[string]V

// Named is a sequence of values with their names.
type Named[V any] = iter.Seq2[string, V]

// InOrder yields the entries of an Index, sorted by name.
func InOrder[V any](i Index[V]) Named[V] {
	return func(yield func(string, V) bool) {
		for _, name := range slices.Sorted(maps.Keys(i)) {
			if !yield(name, i[name]) {
				return
			}
		}
	}
}

func main() {
	menu := Menu{
		"soup":  {Name: "soup", Price: 450},
		"pasta": {Name: "pasta", Price: 1200},
	}
	specials := Specials{"risotto": {Name: "risotto", Price: 1400}}
	fmt.Printf("%T\n", menu)
	fmt.Printf("%T\n", specials)
	fmt.Println(menu.Names())

	stock := Index[int]{"soup": 12, "pasta": 3}
	fmt.Printf("%T\n", stock)
	fmt.Printf("%T\n", Index[Dish]{})

	for name, left := range InOrder(stock) {
		fmt.Println(name, left)
	}
}
