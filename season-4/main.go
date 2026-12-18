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

func (p *Point[F]) Name() string { return p.name }
func (p *Point[F]) declared()    {}

// Declared is any Point, with its F erased.
type Declared interface {
	Name() string
	declared()
}

func main() {
	placed := &Point[OrderPlaced]{name: "order.placed"}
	seated := &Point[TableSeated]{name: "table.seated"}

	fmt.Printf("%T\n%T\n", placed, seated)

	all := []Declared{placed, seated}
	for _, p := range all {
		fmt.Println(p.Name())
	}
}
