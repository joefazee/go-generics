package main

import "fmt"

type Cents int64

type Order struct{ Table int }

type Dish struct{ Name string }

// ID is a string that knows what it identifies.
type ID[T any] string

// CancelOrder cancels one order.
func CancelOrder(id ID[Order]) {
	fmt.Println("cancel order", id)
}

// Settings holds values of many types, by name.
type Settings map[string]any

func main() {
	orderID := ID[Order]("o-17")
	dishID := ID[Dish]("d-4")

	CancelOrder(orderID)
	fmt.Printf("%T %T\n", orderID, dishID)

	settings := Settings{"service_charge": Cents(250), "kitchen_open": true}
	charge := settings["service_charge"].(Cents)
	fmt.Println("service charge:", charge)
	open := settings["kitchen_open"].(Cents)
	fmt.Println("kitchen open:", open)
}
