package main

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestSortKeepsOurType(t *testing.T) {
	prices := Prices{1500, 400, 1200}
	slices.Sort(prices)
	if got := fmt.Sprintf("%T %v", prices, prices); got != "main.Prices [400 1200 1500]" {
		t.Errorf("got %q", got)
	}
}

func TestLoadMenuRunsOnce(t *testing.T) {
	a, b := loadMenu(), loadMenu()
	a["test"] = Dish{"Test", 1}
	defer delete(a, "test")
	if _, ok := b["test"]; !ok {
		t.Error("the second call built a new menu")
	}
}

func TestAsTypeFindsClosedError(t *testing.T) {
	closed, ok := errors.AsType[*ClosedError](order("suya"))
	if !ok || closed.Until != "6pm" {
		t.Errorf("got %v %v", closed, ok)
	}
	if _, ok := errors.AsType[*ClosedError](order("soup")); ok {
		t.Error("soup should not be refused")
	}
}
