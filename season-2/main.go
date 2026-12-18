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

// Drink comes in a bottle, and the bottle has a deposit.
type Drink struct {
	name    string
	price   Cents
	deposit Cents
}

func (d Drink) Price() Cents { return d.price + d.deposit }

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

	drinks := []Drink{{"zobo", 500, 100}, {"chapman", 700, 100}}
	fmt.Println(Total(drinks))

	order := []Priced{dishes[0], drinks[0]}
	fmt.Println(Total(order))
}
