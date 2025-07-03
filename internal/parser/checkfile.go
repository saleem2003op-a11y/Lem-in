package parser

import (
	"lem-in/pkg/utils"
	"os"
	"strings"
)

func CheckFile(filename string) []string {
	file, err := os.ReadFile(filename)
	if err != nil {
		utils.ThrowErr(err)
	}

	data := string(file)
	lines := strings.Split(data, "\n")
	return lines
}
