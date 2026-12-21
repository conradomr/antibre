package main

import "testing"

func TestSignText(t *testing.T) {
	if got := signText("", "Olá"); got != "Olá" {
		t.Fatalf("sem apelido: got %q", got)
	}
	if got := signText("Pedro", "Olá"); got != "*Pedro:*\nOlá" {
		t.Fatalf("com apelido: got %q", got)
	}
}
