package main

import "fmt"

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// Ticket formats anything as a kitchen ticket line.
func Ticket[T any](v T) string {
	return fmt.Sprintf("TICKET %v", v)
}

func main() {
	pie := Dish{Name: "Fish pie", Price: 1450}

	var label func(Dish) string = Ticket
	fmt.Println(label(pie))
}
