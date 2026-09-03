package main

import "testing"

func TestAddress(t *testing.T) {
	t.Setenv("PORT", "9000")
	if got := address(); got != ":9000" {
		t.Fatalf("address() = %q, want %q", got, ":9000")
	}
}

func TestAddressUsesDefaultPort(t *testing.T) {
	t.Setenv("PORT", "")
	if got := address(); got != ":8000" {
		t.Fatalf("address() = %q, want %q", got, ":8000")
	}
}
