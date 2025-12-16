package symbol

import (
	"hack-assembler/parser"
	"testing"
)

func TestSymbolTable(t *testing.T) {
	instructions, err := parser.Parse("../test/Max.asm")
	if err != nil {
		t.Fatalf("Failed to parse Max.asm: %v", err)
	}

	st := NewSymbolTable()
	romAddress := 0
	for _, inst := range instructions {
		if inst.Type == parser.LInstruction {
			st.AddEntry(inst.Symbol, romAddress)
		} else {
			romAddress++
		}
	}

	st.PrintTable()
}
