package main

import "fmt"

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// Menu is a new type.
type Menu map[string]Dish

// Specials is another name for the same type.
type Specials = map[string]Dish

func main() {
	menu := Menu{
		"soup":  {Name: "soup", Price: 450},
		"pasta": {Name: "pasta", Price: 1200},
	}
	specials := Specials{"risotto": {Name: "risotto", Price: 1400}}
	fmt.Printf("%T\n", menu)
	fmt.Printf("%T\n", specials)
}
