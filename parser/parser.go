package parser

import (
	"bufio"
	"os"
	"strings"
)

type InstructionType int

const (
	AInstruction InstructionType = iota
	CInstruction
	LInstruction // Label
)

type Instruction struct {
	Type    InstructionType
	Symbol  string // For A- or L-Instructions
	Dest    string // For C-Instructions
	Comp    string
	Jump    string
}

func Parse(filePath string) ([]Instruction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var instructions []Instruction
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Ignore comments and empty lines
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
        
        // Strip inline comments
        if strings.Contains(line, "//") {
            line = strings.TrimSpace(strings.Split(line, "//")[0])
        }

		if strings.HasPrefix(line, "@") {
			instructions = append(instructions, Instruction{
				Type:   AInstruction,
				Symbol: strings.TrimPrefix(line, "@"),
			})
		} else if strings.HasPrefix(line, "(") && strings.HasSuffix(line, ")") {
			instructions = append(instructions, Instruction{
				Type:   LInstruction,
				Symbol: strings.Trim(line, "()"),
			})
		} else {
			var dest, comp, jump string
			if strings.Contains(line, "=") {
				parts := strings.Split(line, "=")
				dest = parts[0]
				line = parts[1]
			}
			if strings.Contains(line, ";") {
				parts := strings.Split(line, ";")
				comp = parts[0]
				jump = parts[1]
			} else {
				comp = line
			}
			instructions = append(instructions, Instruction{
				Type: CInstruction,
				Dest: dest,
				Comp: comp,
				Jump: jump,
			})
		}
	}

	return instructions, scanner.Err()
}
