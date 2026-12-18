package main

import "fmt"

type Table struct {
	Number int
	Seats  int
}

func Contains[T any](xs []T, x T) bool {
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
}
