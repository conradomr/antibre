package main

import "testing"

func TestReplaceMentions(t *testing.T) {
	mentions := map[string]string{
		"5511900000001": "Fulano",
		"5511900000002": "Ciclano",
	}
	got := replaceMentions("@5511900000001 olha isso, @5511900000002!", mentions)
	want := "@Fulano olha isso, @Ciclano!"
	if got != want {
		t.Fatalf("replaceMentions = %q, want %q", got, want)
	}
}

func TestReplaceMentionsKeepsUnknown(t *testing.T) {
	text := "@5511900000001 oi"
	got := replaceMentions(text, map[string]string{"5511900000001": "5511900000001"})
	if got != text {
		t.Fatalf("replaceMentions = %q, want %q", got, text)
	}
}
