package main

import (
	"fmt"
	"os"

	"github.com/CorentinPinato/lc3-go/tui"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: lc3-tui <program.obj>")
		os.Exit(1)
	}
	if err := tui.Run(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}