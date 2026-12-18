package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

type Dish struct {
	Name string
	Base Cents
}

func (d Dish) Price() Cents { return d.Base }

// TotalDishes adds up a slice of dishes: one type, by hand.
func TotalDishes(items []Dish) Cents {
	var total Cents
	for _, it := range items {
		total += it.Price()
	}
	return total
}

// Priced is anything with a price.
type Priced interface{ Price() Cents }

// TotalPriced adds up anything Priced: an interface.
func TotalPriced(items []Priced) Cents {
	var total Cents
	for _, it := range items {
		total += it.Price()
	}
	return total
}

// Total adds up a slice of any Priced type: a type parameter.
func Total[T Priced](items []T) Cents {
	var total Cents
	for _, it := range items {
		total += it.Price()
	}
	return total
}

type Drink struct {
	Name string
	Base Cents
}

func (d *Drink) Price() Cents { return d.Base }

func main() {
	dishes := []Dish{{"Pepper soup", 1500}, {"Jollof rice", 1200}}
	pointers := []*Dish{&dishes[0], &dishes[1]}
	drinks := []*Drink{{"Zobo", 400}}

	fmt.Println(Total(dishes), Total(pointers), Total(drinks))
}
