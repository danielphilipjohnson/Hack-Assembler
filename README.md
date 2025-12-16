# Hack Assembler

A Go implementation of the Hack computer assembler from the [Nand2Tetris](https://www.nand2tetris.org/) course. The tool converts `.asm` programs into binary `.hack` files and mirrors the behavior expected in the course projects.

## Requirements

- Go 1.21+ (earlier versions may work but are not verified)

## Building and Installing

You can use the assembler directly with `go run` or build a standalone binary.

```bash
# Run in-place
go run . --help

# Build a reusable binary
GOOS=$(go env GOOS) GOARCH=$(go env GOARCH) go build -o bin/hack-assembler ./
./bin/hack-assembler --help

# Or use the Makefile helper
make build
./bin/hack-assembler --help
```

## CLI Usage

```
go run . [flags] <path/to/file.asm>
```

| Flag | Description |
| ---- | ----------- |
| `-debug` | Prints the populated symbol table to stdout after assembly. |
| `-dry-run` | Executes the two-pass assembly logic without writing a `.hack` file. Useful for validation during development. |
| `-out <name>` | Writes the output to the provided filename. Defaults to the input name with a `.hack` extension in the same directory. |

## Typical Workflows

- **Assemble a program**
  ```bash
  go run . test/Add.asm
  # => produces test/Add.hack
  ```

- **Write the output somewhere else**
  ```bash
  go run . -out=output/MyAdd.hack test/Add.asm
  ```

- **Inspect the symbol table without touching the filesystem**
  ```bash
  go run . -debug -dry-run test/MaxL.asm
  ```

When the command completes successfully there is no additional console output unless `-debug` is enabled.

### Example: Assemble `Add.asm`

```bash
# Build the CLI once (optional)
make build

# Assemble the example from the Nand2Tetris suite
./bin/hack-assembler test/Add.asm

# Inspect the generated machine code (should show 16-bit binary lines)
cat test/Add.hack
```

The resulting `test/Add.hack` file contains the three Hack instructions that load `2`, add `3`, and store the sum into `RAM[0]`.

## Project Layout

- `parser/`, `symbol/`, `assembler/` – core packages for parsing Hack assembly and generating machine code.
- `main.go` – CLI entry point; wires the packages together and handles flags.
- `test/` – sample `.asm` programs provided by the Nand2Tetris suite.

## Testing

Unit tests cover the parser, assembler, and symbol logic. Run them with:

```bash
make test
# or
go test ./...

# Static analysis helpers
make lint
```