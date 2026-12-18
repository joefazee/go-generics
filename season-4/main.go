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

func main() {
	orders := Orders{{Table: 1, Bill: 1250}, {Table: 2, Bill: 800}, {Table: 3, Bill: 4300}}
	fmt.Println(orders.Total())
}
