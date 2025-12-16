package output

import (
	"os"
	"strings"
)

func WriteFile(filePath string, binaryCode []string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(strings.Join(binaryCode, "\n") + "\n")
	return err
}