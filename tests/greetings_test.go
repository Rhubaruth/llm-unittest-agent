package tests

import (
	"testing"
	"rhubaruth/llm-unit-tests/greetings"
)

func TestGreeting(t *testing.T) {
	got := greetings.Hello("John")
	want := "Hi, John. Welcome!"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
