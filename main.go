package main

import (
	"fmt"
	"log"
	"os"

	"github.com/CorentinPinato/lc3-go/emu"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: lc3 <program.obj>")
		os.Exit(1)
	}

	cpu := emu.NewCPU()

	if err := emu.LoadObj(os.Args[1], cpu.Mem); err != nil {
		log.Fatalf("load: %v", err)
	}

	if err := cpu.Run(); err != nil {
		log.Fatalf("run: %v", err)
	}
}