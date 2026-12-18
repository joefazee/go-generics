package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Order is one table's order.
type Order struct {
	Table  int
	Dishes []string
}

// Load fills the order from a row like "4:jollof,suya".
func (o *Order) Load(row []byte) error {
	table, dishes, ok := strings.Cut(string(row), ":")
	if !ok {
		return fmt.Errorf("bad row %q", row)
	}
	n, err := strconv.Atoi(table)
	if err != nil {
		return err
	}
	o.Table = n
	o.Dishes = strings.Split(dishes, ",")
	return nil
}

// Loader is anything that can fill itself from a row.
type Loader interface {
	Load(row []byte) error
}

// LoadAll loads one value of type T from every row, through a *T.
func LoadAll[T any, PT interface {
	*T
	Loader
}](rows [][]byte) ([]T, error) {
	var out []T
	for _, row := range rows {
		var v T
		if err := PT(&v).Load(row); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// Ticket follows one order through the kitchen.
type Ticket[P interface{ *Order }] struct {
	order P
}

// Tab is the same idea, fixed with a trailing comma.
type Tab[P *Order,] struct {
	order P
}

func main() {
	var o Order
	err := o.Load([]byte("4:jollof,suya"))
	fmt.Println(o, err)

	rows := [][]byte{[]byte("4:jollof,suya"), []byte("7:egusi")}
	orders, err := LoadAll[Order](rows)
	fmt.Println(orders, err)
}
