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

// TableSeated is called after guests sit down.
type TableSeated func(context.Context, Table) error

// Safely turns a panic in f into an error.
func Safely[F ~func(context.Context, E) error, E any](f F) F {
	return func(ctx context.Context, event E) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("observer panicked: %v", r)
			}
		}()
		return f(ctx, event)
	}
}

// EventName names the event type of a callback type.
func EventName[F ~func(context.Context, E) error, E any]() string {
	var event E
	return fmt.Sprintf("%T", event)
}

func main() {
	ctx := context.Background()

	var placed OrderPlaced = func(ctx context.Context, o Order) error {
		panic("printer on fire")
	}
	placed = Safely(placed)
	fmt.Println("placed:", placed(ctx, Order{Table: 4}))

	var seated TableSeated = func(ctx context.Context, t Table) error {
		panic("no chairs")
	}
	seated = Safely(seated)
	fmt.Printf("seated: %v (%T)\n", seated(ctx, 4), seated)

	fmt.Println(EventName[OrderPlaced](), EventName[TableSeated]())
}
