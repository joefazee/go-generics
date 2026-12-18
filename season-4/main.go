package main

import (
	"fmt"
	"iter"
	"slices"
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
			fmt.Println("  kitchen looks at", d.Name)
			if !yield(d) {
				return
			}
		}
	}
}

// Where yields only the values that keep says yes to.
func Where[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func main() {
	menu := []Dish{{"Tomato soup", 650}, {"Fish pie", 1450}, {"Crab pie", 1850}, {"Lemon tart", 700}}

	expensive := func(d Dish) bool { return d.Price > 1000 }

	big := Where(Dishes(menu), expensive)
	fmt.Printf("%T\n", big)
	for d := range big {
		fmt.Println(d.Name)
		break
	}

	fmt.Println(slices.Collect(big))

	for i, d := range slices.All(menu) {
		fmt.Println(i, d.Name)
	}
}
