package main

import (
	"reflect"
	"testing"
)

// LoadAll[Order] fills real Order values through a *Order.
func TestLoadAll(t *testing.T) {
	rows := [][]byte{[]byte("4:jollof,suya"), []byte("7:egusi")}
	got, err := LoadAll[Order](rows)
	if err != nil {
		t.Fatal(err)
	}
	want := []Order{{4, []string{"jollof", "suya"}}, {7, []string{"egusi"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LoadAll = %v, want %v", got, want)
	}
}

func TestLoadAllBadRow(t *testing.T) {
	if _, err := LoadAll[Order]([][]byte{[]byte("no colon")}); err == nil {
		t.Error("want an error for a row without a colon")
	}
}

// Both fixes of the parsing trap declare a real generic type.
func TestTicketAndTab(t *testing.T) {
	o := &Order{Table: 4}
	ticket := Ticket[*Order]{order: o}
	tab := Tab[*Order]{order: o}
	if ticket.order.Table != 4 || tab.order.Table != 4 {
		t.Error("Ticket and Tab should both hold the order")
	}
}
