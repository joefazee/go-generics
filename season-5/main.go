package main

import (
	"context"
	"fmt"
	"os"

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

// OrderPlaced hears that an order was placed.
type OrderPlaced func(context.Context, Order) error

// OrderCheck may refuse an order with an error.
type OrderCheck func(context.Context, Order) error

// PriceRule changes the price of an order.
type PriceRule func(Order, Cents) Cents

var (
	points   = point.NewSet()
	Printers = point.Provide[Printer](points, "tickets.printers", point.Doc("named ticket printers"))
	Payment  = point.Slot[Checkout](points, "orders.payment", cash, point.Doc("how a table pays"))
	Placed   = point.Observe[OrderPlaced](points, "orders.placed", point.Doc("hears every order"))
	Checks   = point.Guard[OrderCheck](points, "orders.check", point.Doc("may refuse an order"))
	Prices   = point.Provide[PriceRule](points, "orders.price", point.Doc("changes the price"))
)

// cash is how a table pays when nobody plugged in anything else.
func cash(total Cents) string { return fmt.Sprintf("pay %v in cash at the counter", total) }

var tonight = []Order{
	{Table: 4, Dishes: []Dish{{"Jollof rice", 1250}, {"Suya", 900}}},
	{Table: 9, Dishes: []Dish{{"Pepper soup", 1100}, {"Puff-puff", 500}}},
	{Table: 7},
}

func main() {
	pay := must(Payment.Fold())
	placed := must(Placed.Fold())
	check := must(Checks.Fold())

	ctx := context.Background()
	for _, order := range tonight {
		if err := check(ctx, order); err != nil {
			fmt.Println(err)
			continue
		}
		if err := placed(ctx, order); err != nil {
			fmt.Println("placed:", err)
		}
		total := order.Total()
		for _, rule := range Prices.All() {
			total = rule(order, order.Total())
		}
		fmt.Println(pay(total))
	}

	fmt.Println()
	for p := range points.All() {
		i := p.Info()
		fmt.Printf("%-18s %-8s %s\n", i.Name, i.Kind, i.Doc)
	}
}

// must stops the restaurant at startup when a point cannot be folded.
func must[F any](fn F, err error) F {
	if err != nil {
		fmt.Println("startup:", err)
		os.Exit(1)
	}
	return fn
}
