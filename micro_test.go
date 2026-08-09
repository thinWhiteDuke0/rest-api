package main

import "testing"

func TestHello(t *testing.T) {
	if got := Hello(); got != "Hello from microservice" {
		t.Fatalf("Hello() = %q, want %q", got, "Hello from microservice")
	}
}
