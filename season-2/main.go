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

func main() {
	var o Order
	err := o.Load([]byte("4:jollof,suya"))
	fmt.Println(o, err)
}
