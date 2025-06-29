package utils

import (
	"fmt"
	"os"
)

func ThrowErr(msg any) {
	fmt.Print("ERROR: ")
	fmt.Println(msg)
	os.Exit(1)
}
