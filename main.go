package main

import (
	"fmt"
	"os"

	"github.com/vibery-studio/trellocli/internal/cmd"
)

func main() {
	if err := cmd.Dispatch(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
