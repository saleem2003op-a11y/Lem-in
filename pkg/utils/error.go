package utils

import (
	"fmt"
	"os"
)

func ThrowErr(msg interface{}) {
	fmt.Fprint(os.Stderr, "ERROR: ")
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func PrintDebug(msg interface{}) {
	if os.Getenv("DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "DEBUG: %v\n", msg)
	}
}
