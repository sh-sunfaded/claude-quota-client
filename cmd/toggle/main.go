package main

import (
	"fmt"

	"github.com/sh-sunfaded/claude-quota-client/internal/state"
)

func main() {
	newMode := state.Toggle()
	fmt.Printf("Switched to %s mode\n", newMode)
}
