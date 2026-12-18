package main

import "fmt"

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
	Payment.Add("wallet", func(total Cents) string {
		return fmt.Sprintf("charge %v to the phone wallet", total)
	})
}
