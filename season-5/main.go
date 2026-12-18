package main

import "fmt"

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

func main() {
	order := Order{Table: 4, Dishes: []Dish{{"Jollof rice", 1250}, {"Suya", 900}}}
	for _, name := range []string{"kitchen", "receipt", "bar"} {
		fmt.Println(printTicket(name, order))
	}
}

// printTicket grows a case every time someone needs a new printer.
func printTicket(name string, o Order) string {
	switch name {
	case "kitchen":
		return fmt.Sprintf("KITCHEN  table %d: %d dishes", o.Table, len(o.Dishes))
	case "receipt":
		return fmt.Sprintf("RECEIPT  table %d: %v", o.Table, o.Total())
	default:
		return "no printer called " + name
	}
}
