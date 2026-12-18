package main

import (
	"errors"
	"testing"
)

// Checked at compile time: both ways around give a type that implements an interface.
var (
	_ Notifier       = Pager{}
	_ Handler[Order] = Kitchen{}
)

// recorder is a test Notifier that remembers what it was sent.
type recorder struct {
	sent []string
	err  error
}

func (r *recorder) Send(msg string) error {
	r.sent = append(r.sent, msg)
	return r.err
}

func TestNotifyFormatsAnyType(t *testing.T) {
	r := &recorder{}
	if err := Notify(r, Order{Table: 4, Dish: "soup"}); err != nil {
		t.Fatal(err)
	}
	if err := Notify(r, 42); err != nil {
		t.Fatal(err)
	}
	if len(r.sent) != 2 || r.sent[0] != "{4 soup}" || r.sent[1] != "42" {
		t.Fatalf("sent = %q", r.sent)
	}
}

func TestNotifyReturnsTheSendError(t *testing.T) {
	boom := errors.New("pager offline")
	if err := Notify(&recorder{err: boom}, "hello"); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

func TestKitchenHandlesOrders(t *testing.T) {
	var h Handler[Order] = Kitchen{}
	if err := h.Handle(Order{Table: 7, Dish: "pasta"}); err != nil {
		t.Fatal(err)
	}
}
