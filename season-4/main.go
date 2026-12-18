package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Cents int64

func main() {
	prices := []Cents{1450, 650, 700}
	slices.SortFunc(prices, cmp.Compare)
	fmt.Println(prices)

	compare := cmp.Compare
	fmt.Println(compare(650, 700))
}
