package main

import "fmt"

type Order struct{ Table int }

type Dish struct{ Name string }

// ID is a string that knows what it identifies.
type ID[T any] string

// CancelOrder cancels one order.
func CancelOrder(id ID[Order]) {
	fmt.Println("cancel order", id)
}

func main() {
	orderID := ID[Order]("o-17")
	dishID := ID[Dish]("d-4")

	CancelOrder(orderID)
	CancelOrder(dishID)
	fmt.Printf("%T %T\n", orderID, dishID)
}
