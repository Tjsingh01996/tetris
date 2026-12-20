package main

import (
	"fmt"
	"os"
)

func main() {
	screen, err := NewTerminalScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	game := Game{
		Width:  20,
		Height: 10,
	}
	if err := game.Run(screen); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
