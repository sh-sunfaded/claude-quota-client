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
		fmt.Print("C:ERR")
		os.Exit(1)
	}

	mode := state.GetMode()

	var pct float64
	var label string
	if mode == "7d" {
		pct = usage.SevenDay.Utilization
		label = "7d"
	} else {
		pct = usage.FiveHour.Utilization
		label = "5h"
	}

	fmt.Printf("C:%s %.0f%%", label, pct)
}
