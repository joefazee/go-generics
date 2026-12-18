package main

import "fmt"

type Order struct {
	Table int
	Dish  string
}

type Plate string

// OrderStack holds orders waiting at the kitchen pass.
type OrderStack struct {
	items []Order
}

func PushOrder(s *OrderStack, o Order) {
	s.items = append(s.items, o)
}

// PlateStack holds clean plates.
type PlateStack struct {
	items []Plate
}

func PushPlate(s *PlateStack, p Plate) {
	s.items = append(s.items, p)
}

func main() {
	var pass OrderStack
	PushOrder(&pass, Order{Table: 4, Dish: "soup"})
	PushOrder(&pass, Order{Table: 7, Dish: "pasta"})
	fmt.Println(pass.items)

	var plates PlateStack
	PushPlate(&plates, "large")
	PushPlate(&plates, "small")
	fmt.Println(plates.items)
}
