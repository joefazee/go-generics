package main

import "fmt"

// CancelOrder cancels one order.
func CancelOrder(id string) {
	fmt.Println("cancel order", id)
}

func main() {
	orderID := "o-17"
	dishID := "d-4"

	fmt.Println("kitchen has order", orderID)
	CancelOrder(dishID)
}
