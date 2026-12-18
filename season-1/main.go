package main

import "fmt"

type Table struct {
	Number int
	Seats  int
}

func Contains[T comparable](xs []T, x T) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func main() {
	dishes := []string{"soup", "pasta", "tiramisu"}
	fmt.Println(Contains(dishes, "pasta"))

	free := []int{2, 5, 9}
	fmt.Println(Contains(free, 4))

	seated := []Table{{Number: 4, Seats: 2}, {Number: 7, Seats: 6}}
	fmt.Println(Contains(seated, Table{Number: 7, Seats: 6}))

	specials := []any{"soup", []string{"soup", "bread"}}
	fmt.Println(Contains(specials, "soup"))
	fmt.Println(Contains(specials, any([]string{"soup", "bread"})))
}
