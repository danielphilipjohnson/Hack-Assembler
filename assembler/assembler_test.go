package assembler

import (
	"fmt"
	"strings"
	"testing"
)

func TestAssemble(t *testing.T) {
	binaryCode, _, err := Assemble("../test/Add.asm")
	if err != nil {
		t.Fatalf("Assemble failed: %v", err)
	}

	fmt.Println(strings.Join(binaryCode, "\n"))
}

