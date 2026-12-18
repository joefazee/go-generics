package main

import "fmt"

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

type Menu map[string]Dish

// Has reports whether the menu has a dish with this code.
func (m Menu) Has(code string) bool {
	_, ok := m[code]
	return ok
}

func main() {
	lunch := Menu{"soup": {"Tomato soup", 650}, "pie": {"Fish pie", 1450}}
	specials := Menu{"pie": {"Crab pie", 1850}, "tart": {"Lemon tart", 700}}
	fmt.Println(len(lunch), len(specials), lunch.Has("tart"))
}
