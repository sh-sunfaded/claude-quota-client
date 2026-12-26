package main

import (
	"fmt"
	"os"

	"github.com/sh-sunfaded/claude-quota-client/internal/claude"
	"github.com/sh-sunfaded/claude-quota-client/internal/state"
)

func main() {
	usage, err := claude.GetUsage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Print("CLAUDE:ERR")
		os.Exit(1)
	}

	mode := state.GetMode()

	var pct float64
	if mode == "7d" {
		pct = usage.SevenDay.Utilization
	} else {
		pct = usage.FiveHour.Utilization
	}

	fmt.Printf("CLAUDE %.0f%%", pct)
}
