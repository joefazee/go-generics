package main

import (
	"fmt"
	"iter"
)

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// Dishes yields every dish, one at a time.
func Dishes(all []Dish) iter.Seq[Dish] {
	return func(yield func(Dish) bool) {
		for _, d := range all {
			if !yield(d) {
				return
			}
		}
	}
}

func main() {
	menu := []Dish{{"Tomato soup", 650}, {"Fish pie", 1450}, {"Crab pie", 1850}, {"Lemon tart", 700}}

	for d := range Dishes(menu) {
		fmt.Println(d.Name)
	}
}
