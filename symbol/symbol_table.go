package symbol

import "fmt"

type SymbolTable struct {
	table map[string]int
}

func NewSymbolTable() *SymbolTable {
	st := &SymbolTable{
		table: make(map[string]int),
	}
	st.predefineSymbols()
	return st
}

func (st *SymbolTable) predefineSymbols() {
	// Predefined pointers
	st.table["SP"] = 0
	st.table["LCL"] = 1
	st.table["ARG"] = 2
	st.table["THIS"] = 3
	st.table["THAT"] = 4

	// R0-R15
	for i := 0; i < 16; i++ {
		st.table[fmt.Sprintf("R%d", i)] = i
	}

	// Predefined memory-mapped I/O
	st.table["SCREEN"] = 16384
	st.table["KBD"] = 24576
}

func (st *SymbolTable) AddEntry(symbol string, address int) {
	st.table[symbol] = address
}

func (st *SymbolTable) Contains(symbol string) bool {
	_, ok := st.table[symbol]
	return ok
}

func (st *SymbolTable) GetAddress(symbol string) int {
	return st.table[symbol]
}

func (st *SymbolTable) PrintTable() {
    for k, v := range st.table {
        fmt.Printf("Symbol: %s, Address: %d\n", k, v)
    }
}

