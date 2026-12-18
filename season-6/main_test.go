package main

import (
	"fmt"
	"testing"
)

// grill proves that Kitchen[Dish] is an ordinary interface a type can implement.
type grill struct{}

func (grill) Prepare(d Dish) Dish { d.Name = "grilled " + d.Name; return d }

var _ Kitchen[Dish] = grill{}

func TestTheTenFixes(t *testing.T) {
	if got := Label(Cents(450)) + "/" + Label("soup") + "/" + Label(true); got != "a price/a dish name/something else" {
		t.Errorf("Label: %q", got)
	}
	if got := NameOf(Drink{Name: "Zobo"}); got != "Zobo" {
		t.Errorf("NameOf: %q", got)
	}
	if got := Biggest([]Cents{450, 1200, 800}); got != 1200 {
		t.Errorf("Biggest: %v", got)
	}
	if got, want := fmt.Sprintf("%T %v", WithTip(Cents(1000)), WithTip(Cents(1000))), "main.Cents 1150"; got != want {
		t.Errorf("WithTip: %q", got)
	}
	if got := WithTip(10.0); got != 11.5 {
		t.Errorf("WithTip(10.0): %v", got)
	}
	if special.Key != "soup" || special.Val != 450 {
		t.Errorf("special: %+v", special)
	}
	var pass Stack[Cents]
	pass.Push(450)
	pass.Push(1200)
	if got := SumStack(&pass); got != 1650 {
		t.Errorf("SumStack: %v", got)
	}
	if got := (grill{}).Prepare(Dish{Name: "fish"}).Name; got != "grilled fish" {
		t.Errorf("Kitchen: %q", got)
	}
	var p Printer = Receipt{}
	if got := p.Print(special); got != "receipt: {soup 450}" {
		t.Errorf("Print: %q", got)
	}
	zipped := Zip([]string{"soup", "rice", "zobo"}, []Cents{450, 1200})
	if got := fmt.Sprint(zipped); got != "[{soup 450} {rice 1200}]" {
		t.Errorf("Zip: %s", got)
	}
	if got := Double(2.5); got != 5 {
		t.Errorf("Double: %v", got)
	}
	var id ID[Dish] = "dish-7"
	// go run prints main.ID[main.Dish]; under go test the type argument shows the import path.
	if got := fmt.Sprintf("%T", id); got != "main.ID[main.Dish]" && got != "main.ID[kitchen.Dish]" {
		t.Errorf("ID: %s", got)
	}
}
