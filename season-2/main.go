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

func main() {
	dishes := []Dish{{"jollof", 1200}, {"suya", 800}}
	fmt.Println(dishes)
}
