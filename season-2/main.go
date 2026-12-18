package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

// Dish is one plate on the menu.
type Dish struct {
	name  string
	price Cents
}

func (d Dish) Price() Cents { return d.price }

// Priced is anything with a price.
type Priced interface {
	Price() Cents
}

// Total adds up the price of every item.
func Total[T Priced](items []T) Cents {
	var sum Cents
	for _, item := range items {
		sum += item.Price()
	}
	return sum
}

func main() {
	dishes := []Dish{{"jollof", 1200}, {"suya", 800}}
	fmt.Println(Total(dishes))
}
