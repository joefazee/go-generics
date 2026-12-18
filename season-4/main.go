package main

import (
	"context"
	"fmt"
)

type Order struct{ Table int }

type OrderPlaced func(context.Context, Order) error

type TableSeated func(context.Context, int) error

// Point is a named place where callbacks of type F plug in.
type Point[F any] struct{ name string }

func main() {
	placed := &Point[OrderPlaced]{name: "order.placed"}
	seated := &Point[TableSeated]{name: "table.seated"}

	points := []*Point{placed, seated}
	fmt.Println(len(points))
}
