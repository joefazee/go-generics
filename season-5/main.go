package main

import (
	"fmt"

	"kitchen/point"
)

type Cents int64

func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

type Table int

type Dish struct {
	Name  string
	Price Cents
}

type Order struct {
	Table  Table
	Dishes []Dish
}

func (o Order) Total() Cents {
	var total Cents
	for _, d := range o.Dishes {
		total += d.Price
	}
	return total
}

// Printer turns an order into a ticket.
type Printer func(Order) string

// Checkout charges a total and says how.
type Checkout func(Cents) string

var (
	points   = point.NewSet()
	Printers = point.Provide[Printer](points, "tickets.printers", point.Doc("named ticket printers"))
	Payment  = point.Provide[Checkout](points, "orders.payment", point.Doc("how a table pays"))
)

func main() {
	order := Order{Table: 4, Dishes: []Dish{{"Jollof rice", 1250}, {"Suya", 900}}}
	for _, name := range []string{"kitchen", "receipt", "bar"} {
		ticket, ok := Printers.Pick(name)
		if !ok {
			fmt.Println("no printer called", name)
			continue
		}
		fmt.Println(ticket(order))
	}

	var pay Checkout
	for _, fn := range Payment.All() {
		pay = fn
	}
	fmt.Println(pay(order.Total()))

	fmt.Println()
	for p := range points.All() {
		i := p.Info()
		fmt.Printf("%-18s %-8s %s\n", i.Name, i.Kind, i.Doc)
	}
}
