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

// SafelyOrderPlaced turns a panic in f into an error.
func SafelyOrderPlaced(f OrderPlaced) OrderPlaced {
	return func(ctx context.Context, o Order) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("observer panicked: %v", r)
			}
		}()
		return f(ctx, o)
	}
}

func main() {
	ctx := context.Background()

	var placed OrderPlaced = func(ctx context.Context, o Order) error {
		panic("printer on fire")
	}
	placed = SafelyOrderPlaced(placed)
	fmt.Println("placed:", placed(ctx, Order{Table: 4}))
}
