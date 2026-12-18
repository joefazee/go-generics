package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// Ticket formats anything as a kitchen ticket line.
func Ticket[T any](v T) string {
	return fmt.Sprintf("TICKET %v", v)
}

// Receipt formats one dish for the customer.
func Receipt(d Dish) string {
	return fmt.Sprintf("%s ... %d", d.Name, d.Price)
}

// Shout is what the literal wanted to be: a declared generic function.
func Shout[T any](v T) string {
	return fmt.Sprintf("%v!", v)
}

func main() {
	pie := Dish{Name: "Fish pie", Price: 1450}

	var label func(Dish) string = Ticket
	fmt.Println(label(pie))

	prices := []Cents{1450, 650, 700}
	slices.SortFunc(prices, cmp.Compare)
	fmt.Println(prices)

	formats := []func(Dish) string{Ticket, Receipt}
	for _, format := range formats {
		fmt.Println(format(pie))
	}

	fmt.Println(Shout(pie))
}
