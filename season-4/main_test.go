package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestSafelyTurnsAPanicIntoAnError(t *testing.T) {
	var placed OrderPlaced = func(context.Context, Order) error { panic("printer on fire") }
	err := Safely(placed)(context.Background(), Order{Table: 4})
	if err == nil || !strings.Contains(err.Error(), "printer on fire") {
		t.Fatalf("err = %v", err)
	}
}

func TestSafelyPassesErrorsAndSuccessThrough(t *testing.T) {
	refused := errors.New("kitchen closed")
	var seated TableSeated = func(_ context.Context, t Table) error {
		if t == 13 {
			return refused
		}
		return nil
	}
	safe := Safely(seated)
	if err := safe(context.Background(), 13); err != refused {
		t.Fatalf("err = %v, want %v", err, refused)
	}
	if err := safe(context.Background(), 4); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
}

func TestSafelyGivesBackTheCallersType(t *testing.T) {
	var seated TableSeated = func(context.Context, Table) error { return nil }
	if typ := reflect.TypeOf(Safely(seated)).String(); typ != "main.TableSeated" {
		t.Fatalf("Safely returned %s", typ)
	}
}

func TestEIsReadOutOfF(t *testing.T) {
	if got := EventName[OrderPlaced](); got != "main.Order" {
		t.Fatalf("EventName[OrderPlaced]() = %s", got)
	}
	if got := EventName[TableSeated](); got != "main.Table" {
		t.Fatalf("EventName[TableSeated]() = %s", got)
	}
}
