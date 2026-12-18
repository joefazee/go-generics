package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

type Dish struct {
	Name string
	Base Cents
}

type Order struct {
	Table  int
	Dishes []Dish
}

// TableTotal adds up what one table owes.
func TableTotal(orders []Order, table int) Cents {
	var total Cents
	for _, o := range orders {
		if o.Table != table {
			continue
		}
		for _, d := range o.Dishes {
			total += d.Base
		}
	}
	return total
}

// Notifier tells someone that an order is ready.
type Notifier interface {
	Notify(table int, msg string) error
}

type Pager struct{ Name string }

func (p Pager) Notify(table int, msg string) error {
	fmt.Printf("[%s] table %d: %s\n", p.Name, table, msg)
	return nil
}

// Announce tells n that an order is ready.
func Announce[N Notifier](n N, o Order) error {
	return n.Notify(o.Table, "your order is ready")
}

type Drink struct {
	Name   string
	Base   Cents
	Refill bool
}

type Combo struct {
	Dishes   []Dish
	Discount Cents
}

// PriceOf works out what one item costs.
func PriceOf[T Dish | Drink | Combo](item T) Cents {
	switch v := any(item).(type) {
	case Dish:
		return v.Base
	case Drink:
		if v.Refill {
			return v.Base + 100
		}
		return v.Base
	case Combo:
		var total Cents
		for _, d := range v.Dishes {
			total += d.Base
		}
		return total - v.Discount
	}
	panic("unreachable")
}

func main() {
	soup := Dish{"Pepper soup", 1500}
	rice := Dish{"Jollof rice", 1200}
	zobo := Drink{"Zobo", 400, true}
	lunch := Combo{[]Dish{soup, rice}, 300}

	orders := []Order{
		{Table: 4, Dishes: []Dish{soup, rice}},
		{Table: 7, Dishes: []Dish{rice}},
		{Table: 4, Dishes: []Dish{soup}},
	}
	fmt.Println("table 4 owes", TableTotal(orders, 4))

	if err := Announce(Pager{"kitchen"}, orders[0]); err != nil {
		fmt.Println(err)
	}

	fmt.Println(PriceOf(soup), PriceOf(zobo), PriceOf(lunch))
}
