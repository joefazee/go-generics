package main

import (
	"fmt"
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

func (i Index[V]) Names() []string {
	return slices.Sorted(maps.Keys(i))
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
}
