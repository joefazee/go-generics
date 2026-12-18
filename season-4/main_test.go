package main

import (
	"maps"
	"reflect"
	"testing"
)

func menus() (Menu, Menu) {
	lunch := Menu{"soup": {"Tomato soup", 650}, "pie": {"Fish pie", 1450}}
	specials := Menu{"pie": {"Crab pie", 1850}, "tart": {"Lemon tart", 700}}
	return lunch, specials
}

func TestMergeKeepsMenu(t *testing.T) {
	lunch, specials := menus()
	today := Merge(lunch, specials)
	if typ := reflect.TypeOf(today).String(); typ != "main.Menu" {
		t.Fatalf("Merge returned %s, want main.Menu", typ)
	}
	if len(today) != 3 || !today.Has("tart") || today["pie"].Name != "Crab pie" {
		t.Fatalf("today = %v", today)
	}
}

func TestMergeLeavesItsInputsAlone(t *testing.T) {
	lunch, specials := menus()
	Merge(lunch, specials)
	if len(lunch) != 2 || lunch["pie"].Name != "Fish pie" || len(specials) != 2 {
		t.Fatal("Merge changed an input")
	}
}

func TestKAndVAreReadOutOfM(t *testing.T) {
	lunch, specials := menus()
	full := Merge[Menu, string, Dish](lunch, specials)
	if !maps.Equal(full, Merge(lunch, specials)) {
		t.Fatal("explicit and inferred instantiations differ")
	}
}

func TestMapsCloneHasTheSameShape(t *testing.T) {
	lunch, _ := menus()
	if typ := reflect.TypeOf(maps.Clone(lunch)).String(); typ != "main.Menu" {
		t.Fatalf("maps.Clone returned %s", typ)
	}
}
