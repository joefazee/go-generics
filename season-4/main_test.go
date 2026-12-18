package main

import (
	"reflect"
	"testing"
)

func TestIDsOfDifferentThingsAreDifferentTypes(t *testing.T) {
	order, dish := ID[Order]("o-17"), ID[Dish]("d-4")
	if reflect.TypeOf(order) == reflect.TypeOf(dish) {
		t.Fatal("ID[Order] and ID[Dish] are the same type")
	}
	// The honest limit: an explicit conversion still gets through,
	// because both are built on string.
	if converted := ID[Order](dish); converted != "d-4" {
		t.Fatalf("converted = %q", converted)
	}
}

func TestIDHoldsNoT(t *testing.T) {
	if reflect.TypeOf(ID[Order]("")).Kind() != reflect.String {
		t.Fatal("ID[Order] is not just a string")
	}
	if size := reflect.TypeOf(Key[Order]{}).Size(); size != reflect.TypeOf("").Size() {
		t.Fatalf("Key[Order] is %d bytes, a string is %d", size, reflect.TypeOf("").Size())
	}
}

func TestTypedKeys(t *testing.T) {
	s := Settings{}
	Put(s, ServiceCharge, 250)
	Put(s, KitchenOpen, true)

	charge, ok := Get(s, ServiceCharge)
	if !ok || charge != 250 || reflect.TypeOf(charge).String() != "main.Cents" {
		t.Fatalf("charge = %v (%T), %v", charge, charge, ok)
	}
	open, ok := Get(s, KitchenOpen)
	if !ok || !open {
		t.Fatalf("open = %v, %v", open, ok)
	}
}

func TestGetNeverPanics(t *testing.T) {
	s := Settings{}
	if v, ok := Get(s, ServiceCharge); ok || v != 0 {
		t.Fatalf("missing key gave %v, %v", v, ok)
	}
	s["kitchen_open"] = "yes" // written around the key, on purpose
	if v, ok := Get(s, KitchenOpen); ok || v {
		t.Fatalf("wrongly typed value gave %v, %v", v, ok)
	}
}
