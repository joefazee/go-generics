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

// Set is every point the restaurant declares.
type Set struct {
	points []Declared
}

// Declare adds a point for callbacks of type F.
func Declare[F any](s *Set, name string) *Point[F] {
	p := &Point[F]{name: name}
	s.points = append(s.points, p)
	return p
}

// Find gets a point back, with its type, by name.
func Find[F any](s *Set, name string) (*Point[F], bool) {
	for _, d := range s.points {
		if p, ok := d.(*Point[F]); ok && p.Name() == name {
			return p, true
		}
	}
	return nil, false
}

func main() {
	set := new(Set)
	placed := Declare[OrderPlaced](set, "order.placed")
	Declare[TableSeated](set, "table.seated")

	fmt.Printf("%T\n", placed)
	for _, p := range set.points {
		fmt.Println(p.Name())
	}

	found, ok := Find[OrderPlaced](set, "order.placed")
	fmt.Println(found == placed, ok)

	wrong, ok := Find[TableSeated](set, "order.placed")
	fmt.Printf("%v %v\n", wrong, ok)
}
