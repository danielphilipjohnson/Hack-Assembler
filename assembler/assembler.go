package assembler

import (
	"fmt"
	"hack-assembler/code"
	"hack-assembler/parser"
	"hack-assembler/symbol"
	"strconv"
)

func Assemble(filePath string) ([]string, *symbol.SymbolTable, error) {
	// Build Symbol Table
	instructions, err := parser.Parse(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse file: %w", err)
	}

	st := symbol.NewSymbolTable()
	romAddress := 0
	for _, inst := range instructions {
		if inst.Type == parser.LInstruction {
			st.AddEntry(inst.Symbol, romAddress)
		} else {
			romAddress++
		}
	}

	// Generate Code
	var binaryCode []string
	nextRAMAddress := 16

	for _, inst := range instructions {
		switch inst.Type {
		case parser.AInstruction:
			address, err := strconv.Atoi(inst.Symbol)
			if err != nil {
				// It's a symbol, not a number
				if !st.Contains(inst.Symbol) {
					st.AddEntry(inst.Symbol, nextRAMAddress)
					nextRAMAddress++
				}
				address = st.GetAddress(inst.Symbol)
			}
			binaryCode = append(binaryCode, fmt.Sprintf("%016b", address))

		case parser.CInstruction:
			translated, err := code.TranslateCInstruction(inst.Dest, inst.Comp, inst.Jump)
			if err != nil {
				return nil, nil, fmt.Errorf("failed to translate C-instruction: %w", err)
			}
			binaryCode = append(binaryCode, translated)

		case parser.LInstruction:
			// Do nothing, labels are handled in the first pass
		}
	}

	return binaryCode, st, nil
}
