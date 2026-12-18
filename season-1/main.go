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

func main() {
	fmt.Println(Max(3, 7), Max(12.5, 9.75))
}
