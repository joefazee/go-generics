package main

import (
	"reflect"
	"testing"
)

func TestFirst(t *testing.T) {
	orders := []Order{{Table: 4}, {Table: 7}}
	if o, ok := First(orders); !ok || o.Table != 4 {
		t.Errorf("First(orders) = %+v, %v", o, ok)
	}
	if o, ok := First([]Order{}); ok || !reflect.DeepEqual(o, Order{}) {
		t.Errorf("First(empty) = %+v, %v", o, ok)
	}
	if s, ok := First([]string(nil)); ok || s != "" {
		t.Errorf("First(nil) = %q, %v", s, ok)
	}
}

// var zero T and *new(T) are the same value: the zero value of T.
func TestZeroForms(t *testing.T) {
	check := func(name string, a, b any) {
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: %#v != %#v", name, a, b)
		}
	}
	var zo Order
	check("Order", zo, *new(Order))
	var zs string
	check("string", zs, *new(string))
	var zp *Order
	check("*Order", zp, *new(*Order))
}

func TestFind(t *testing.T) {
	orders := []Order{{Table: 4}, {Table: 7, Dishes: []string{"pasta"}}}
	if o, ok := Find(orders, func(o Order) bool { return o.Table == 7 }); !ok || o.Dishes[0] != "pasta" {
		t.Errorf("Find(7) = %+v, %v", o, ok)
	}
	if o, ok := Find(orders, func(o Order) bool { return o.Table == 9 }); ok || o.Table != 0 {
		t.Errorf("Find(9) = %+v, %v", o, ok)
	}
}
