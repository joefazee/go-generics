package main

import (
	"context"
	"fmt"
)

type Table int

type Order struct{ Table Table }

type OrderPlaced func(context.Context, Order) error

type TableSeated func(context.Context, Table) error

// Point is a named place where callbacks of type F plug in.
type Point[F any] struct {
	name string
}

func main() {
	placed := &Point[OrderPlaced]{name: "order.placed"}
	seated := &Point[TableSeated]{name: "table.seated"}

	fmt.Printf("%T\n%T\n", placed, seated)

	all := []any{placed, seated}
	for _, p := range all {
		fmt.Println(p.name)
	}
}
