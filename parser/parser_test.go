package parser

import (
	"fmt"
	"testing"
)

func TestParse(t *testing.T) {
	instructions, err := Parse("../test/Add.asm")
	if err != nil {
		t.Fatalf("Failed to parse Add.asm: %v", err)
	}

	for _, inst := range instructions {
		switch inst.Type {
		case AInstruction:
			fmt.Printf("A-Instruction: @%s\n", inst.Symbol)
		case CInstruction:
			fmt.Printf("C-Instruction: dest=%s; comp=%s; jump=%s\n", inst.Dest, inst.Comp, inst.Jump)
		case LInstruction:
			fmt.Printf("L-Instruction: (%s)\n", inst.Symbol)
		}
	}
}
