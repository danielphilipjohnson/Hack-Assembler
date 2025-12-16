package main

import (
	"flag"
	"fmt"
	"hack-assembler/assembler"
	"hack-assembler/output"
	"strings"
)

func main() {
	debug := flag.Bool("debug", false, "Enable debug mode to print symbol table")
	dryRun := flag.Bool("dry-run", false, "Perform a dry run without writing the output file")
	outFile := flag.String("out", "", "Specify the output file name")
	flag.Parse()

	if len(flag.Args()) != 1 {
		fmt.Println("Usage: go run . [flags] <assembly_file.asm>")
		return
	}

	filePath := flag.Args()[0]
	binaryCode, symTable, err := assembler.Assemble(filePath)
	if err != nil {
		fmt.Printf("Error during assembly: %v\n", err)
		return
	}

	if *debug {
		fmt.Println("Symbol Table:")
		symTable.PrintTable()
	}

	if !*dryRun {
		outputFileName := *outFile
		if outputFileName == "" {
			outputFileName = strings.TrimSuffix(filePath, ".asm") + ".hack"
		}
		if err := output.WriteFile(outputFileName, binaryCode); err != nil {
			fmt.Printf("Error writing output file: %v\n", err)
		}
	}
}
