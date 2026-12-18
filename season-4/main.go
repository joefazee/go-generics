package main

import "fmt"

type Cents int64

type Order struct {
	Table int
	Bill  Cents
}

type Orders []Order

// Total adds up every bill.
func (o Orders) Total() Cents {
	var sum Cents
	for _, order := range o {
		sum += order.Bill
	}
	return sum
}

// Filter keeps the elements that keep says yes to.
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	var out S
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Last returns the last element, if there is one.
func Last[S ~[]E, E any](s S) (E, bool) {
	if len(s) == 0 {
		var zero E
		return zero, false
	}
	return s[len(s)-1], true
}

func main() {
	orders := Orders{{Table: 1, Bill: 1250}, {Table: 2, Bill: 800}, {Table: 3, Bill: 4300}}
	fmt.Println(orders.Total())

	big := Filter(orders, func(o Order) bool { return o.Bill > 1000 })
	fmt.Printf("%v %T\n", big.Total(), big)

	last, ok := Last(orders)
	fmt.Printf("%v %T %v\n", last, last, ok)
}
