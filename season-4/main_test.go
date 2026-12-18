package main

import (
	"reflect"
	"testing"
)

func typeOf(v any) string { return reflect.TypeOf(v).String() }

func TestArgumentsDecideT(t *testing.T) {
	if got := typeOf(Max(3, 7)); got != "int" {
		t.Fatalf("Max(3, 7) is %s, want int", got)
	}
}

func TestUntypedConstantsTakeTheLargestKind(t *testing.T) {
	r := Max(4, 4.5)
	if got := typeOf(r); got != "float64" || r != 4.5 {
		t.Fatalf("Max(4, 4.5) = %v (%s), want 4.5 (float64)", r, got)
	}
}

func TestTypedArgumentWins(t *testing.T) {
	b := Max(Cents(450), 900)
	if got := typeOf(b); got != "main.Cents" || b != 900 {
		t.Fatalf("Max(Cents(450), 900) = %v (%s), want 900 (main.Cents)", b, got)
	}
}

func TestAssignmentDecidesT(t *testing.T) {
	var reset func() Cents = Zero
	if got := typeOf(reset); got != "func() main.Cents" {
		t.Fatalf("reset is %s", got)
	}
	if reset() != 0 || Zero[Cents]() != 0 {
		t.Fatal("zero value of Cents is not 0")
	}
}
