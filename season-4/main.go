package main

import (
	"context"
	"fmt"
)

type Table int

type Order struct {
	Table Table
}

// OrderPlaced is called after an order is placed.
type OrderPlaced func(context.Context, Order) error

func main() {
	ctx := context.Background()

	var placed OrderPlaced = func(ctx context.Context, o Order) error {
		panic("printer on fire")
	}
	fmt.Println("placed:", placed(ctx, Order{Table: 4}))
}
