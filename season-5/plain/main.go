// The same evening with no extension points: every step is a plain call.
package main

import (
	"errors"
	"fmt"
	"time"
)

type Cents int64

func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

type Dish struct {
	Name  string
	Price Cents
}

type Order struct {
	Table  int
	Dishes []Dish
}

func (o Order) Total() Cents {
	var total Cents
	for _, d := range o.Dishes {
		total += d.Price
	}
	return total
}

func main() {
	tonight := []Order{
		{Table: 4, Dishes: []Dish{{"Jollof rice", 1250}, {"Suya", 900}}},
		{Table: 9, Dishes: []Dish{{"Pepper soup", 1100}, {"Puff-puff", 500}}},
		{Table: 7},
	}
	for _, o := range tonight {
		if err := check(o); err != nil {
			fmt.Println(err)
			continue
		}
		start := time.Now()
		time.Sleep(20 * time.Millisecond) // the kitchen printer is slow
		fmt.Printf("KITCHEN  table %d: %d dishes\n", o.Table, len(o.Dishes))
		fmt.Printf("timing: table %d took %v\n", o.Table, time.Since(start).Round(10*time.Millisecond))

		total := o.Total() - 500 // happy hour
		total += total / 10      // service
		fmt.Printf("charge %v to the card on file\n", total)
	}
}

func check(o Order) error {
	if o.Table != 4 && o.Table != 7 {
		return fmt.Errorf("table %d is not seated", o.Table)
	}
	if len(o.Dishes) == 0 {
		return errors.New("nothing to cook")
	}
	return nil
}
