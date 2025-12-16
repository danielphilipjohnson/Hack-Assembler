package code

import (
	"testing"
)

func TestTranslateCInstruction(t *testing.T) {
	got, err := TranslateCInstruction("D", "M+1", "")
	if err != nil {
		t.Fatalf("TranslateCInstruction failed: %v", err)
	}
	want := "1111110111010000"
	if got != want {
		t.Errorf("TranslateCInstruction(\"D\", \"M+1\", \"\") = %s; want %s", got, want)
	}
}
