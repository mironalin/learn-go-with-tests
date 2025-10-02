package main

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Alin")
	want := "Hello, Alin"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
