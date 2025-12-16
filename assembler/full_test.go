package assembler

import (
	"io/ioutil"
	"strings"
	"testing"
)

func TestFullAssembly(t *testing.T) {
	testCases := []string{"Add", "Max", "Fill", "computerJump", "Mult", "Pong"}

	for _, tc := range testCases {
		t.Run(tc, func(t *testing.T) {
			asmFile := "../test/" + tc + ".asm"
			hackFile := "../test/" + tc + ".hack"

			binaryCode, _, err := Assemble(asmFile)
			if err != nil {
				t.Fatalf("Assemble failed: %v", err)
			}

			expected, err := ioutil.ReadFile(hackFile)
			if err != nil {
				t.Fatalf("Failed to read .hack file: %v", err)
			}

			got := strings.Join(binaryCode, "\n") + "\n"
			if string(expected) != got {
				t.Errorf("Assembled code does not match expected output.\nGot:\n%s\nWant:\n%s", got, string(expected))
			}
		})
	}
}