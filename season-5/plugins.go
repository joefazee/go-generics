package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Code from other teams plugs into our points here. main.go never changes for it.
func init() {
	Printers.Add("kitchen", func(o Order) string {
		return fmt.Sprintf("KITCHEN  table %d: %d dishes", o.Table, len(o.Dishes))
	})
	Printers.Add("receipt", func(o Order) string {
		return fmt.Sprintf("RECEIPT  table %d: %v", o.Table, o.Total())
	})
	Printers.Add("bar", func(o Order) string {
		return fmt.Sprintf("BAR      table %d: any drinks?", o.Table)
	})
	Payment.Add("card", func(total Cents) string {
		return fmt.Sprintf("charge %v to the card on file", total)
	})
	Placed.Add("kitchen", func(ctx context.Context, o Order) error {
		fmt.Printf("kitchen: cooking for table %d\n", o.Table)
		return nil
	})
	Placed.Add("loyalty", func(ctx context.Context, o Order) error {
		fmt.Printf("loyalty: %d points for table %d\n", o.Total()/100, o.Table)
		return nil
	})
	Placed.Add("stock", func(ctx context.Context, o Order) error {
		fmt.Printf("stock: %d dishes taken from the shelf\n", len(o.Dishes))
		return nil
	})
	Checks.Add("tables", func(ctx context.Context, o Order) error {
		if o.Table != 4 && o.Table != 7 {
			return fmt.Errorf("table %d is not seated", o.Table)
		}
		return nil
	})
	Checks.Add("kitchen", func(ctx context.Context, o Order) error {
		if len(o.Dishes) == 0 {
			return errors.New("nothing to cook")
		}
		return nil
	})
	Prices.Add("happy hour", func(o Order, total Cents) Cents {
		next := total - 500
		fmt.Printf("happy hour: %v -> %v\n", total, next)
		return next
	})
	Prices.Add("service", func(o Order, total Cents) Cents {
		next := total + total/10
		fmt.Printf("service: %v -> %v\n", total, next)
		return next
	})
	Taking.Add("timing", func(next TakeOrder) TakeOrder {
		return func(ctx context.Context, o Order) error {
			start := time.Now()
			err := next(ctx, o)
			fmt.Printf("timing: table %d took %v\n", o.Table, time.Since(start).Round(10*time.Millisecond))
			return err
		}
	})
	Taking.Add("logging", func(next TakeOrder) TakeOrder {
		return func(ctx context.Context, o Order) error {
			fmt.Println("log: taking table", o.Table)
			err := next(ctx, o)
			fmt.Println("log: took table", o.Table)
			return err
		}
	})
}
