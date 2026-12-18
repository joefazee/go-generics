package main

import "fmt"

type Order struct {
	Table int
	Dish  string
}

// OrderStack holds orders waiting at the kitchen pass.
type OrderStack struct {
	items []Order
}

func PushOrder(s *OrderStack, o Order) {
	s.items = append(s.items, o)
}

func main() {
	var pass OrderStack
	PushOrder(&pass, Order{Table: 4, Dish: "soup"})
	PushOrder(&pass, Order{Table: 7, Dish: "pasta"})
	fmt.Println(pass.items)
}
