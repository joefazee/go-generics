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

// Map, Filter and Reduce, the way other languages do it.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func Reduce[T, A any](xs []T, start A, f func(A, T) A) A {
	acc := start
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

// TableTotal adds up what one table owes.
func TableTotal(orders []Order, table int) Cents {
	return Reduce(
		Map(
			Filter(orders, func(o Order) bool { return o.Table == table }),
			func(o Order) Cents {
				return Reduce(o.Dishes, Cents(0), func(sum Cents, d Dish) Cents { return sum + d.Base })
			},
		),
		Cents(0),
		func(sum, c Cents) Cents { return sum + c },
	)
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
