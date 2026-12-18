package main

import "fmt"

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// List is a slice with methods.
type List[E any] []E

// MapList is the old way: a function for the whole package.
func MapList[E, R any](l List[E], f func(E) R) List[R] {
	out := make(List[R], 0, len(l))
	for _, v := range l {
		out = append(out, f(v))
	}
	return out
}

func price(d Dish) Cents { return d.Price }

func dollars(c Cents) string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

func main() {
	menu := List[Dish]{{"soup", 450}, {"pasta", 1200}, {"risotto", 1400}}

	fmt.Println(MapList(MapList(menu, price), dollars))
}
