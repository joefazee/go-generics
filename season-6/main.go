package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
)

// Cents is money, counted in cents.
type Cents int64

// Prices is our own slice type.
type Prices []Cents

type Dish struct {
	Name string
	Base Cents
}

// Menu maps a short name to a dish.
type Menu map[string]Dish

// loadMenu builds the menu once, the first time anyone asks.
var loadMenu = sync.OnceValue(func() Menu {
	fmt.Println("loading the menu...")
	return Menu{
		"jollof": {"Jollof rice", 1200},
		"soup":   {"Pepper soup", 1500},
		"zobo":   {"Zobo", 400},
	}
})

// ClosedError says the kitchen is closed.
type ClosedError struct{ Until string }

func (e *ClosedError) Error() string { return "kitchen closed until " + e.Until }

func order(name string) error {
	if name == "suya" {
		return fmt.Errorf("order %q: %w", name, &ClosedError{Until: "6pm"})
	}
	return nil
}

func main() {
	prices := Prices{1500, 400, 1200}
	sorted := slices.Clone(prices)
	slices.Sort(sorted)
	fmt.Printf("%T %v, still %v\n", sorted, sorted, prices)

	menu := loadMenu()
	fmt.Println(slices.Sorted(maps.Keys(menu)))
	fmt.Println(len(loadMenu()), "dishes, and no second load")

	err := order("suya")
	if closed, ok := errors.AsType[*ClosedError](err); ok {
		fmt.Println(err)
		fmt.Println("come back at", closed.Until)
	}
}
