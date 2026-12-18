package main

import "fmt"

type Dish struct {
	Name  string
	Price float64
}

type Order struct {
	Table  int
	Dishes []string
}

func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

type Saver interface {
	Save() string
}

func (o Order) Save() string {
	return fmt.Sprintf("table %d: sent to the kitchen printer", o.Table)
}

func (d Dish) Save() string {
	return fmt.Sprintf("%s: written to the menu file", d.Name)
}

func SaveAll(items []Saver) {
	for _, item := range items {
		fmt.Println(item.Save())
	}
}

func (o Order) String() string {
	return fmt.Sprintf("table %d, %d dishes", o.Table, len(o.Dishes))
}

func Describe[T fmt.Stringer](v T) string {
	return "order: " + v.String()
}

func main() {
	fmt.Println(Max(3, 7), Max(12.5, 9.75))

	SaveAll([]Saver{Order{Table: 4}, Dish{Name: "Tiramisu"}})

	fmt.Println(Describe(Order{Table: 7, Dishes: []string{"pasta", "tiramisu"}}))
}
