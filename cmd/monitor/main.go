package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sh-sunfaded/claude-quota-client/internal/claude"
	"github.com/sh-sunfaded/claude-quota-client/internal/state"
)

func main() {
	modeFlag := flag.String("mode", "", "Output mode: 5h, 7d")
	flag.Parse()

	usage, err := claude.GetUsage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Print("CLAUDE:ERR")
		os.Exit(1)
	}

	if *modeFlag != "" {
		// Flag mode: output just the percentage (label provides the prefix)
		var pct float64
		if *modeFlag == "7d" {
			pct = usage.SevenDay.Utilization
		} else {
			pct = usage.FiveHour.Utilization
		}
		fmt.Printf("%.0f%%", pct)
	} else {
		// Default: output with CLAUDE prefix
		mode := state.GetMode()
		var pct float64
		if mode == "7d" {
			pct = usage.SevenDay.Utilization
		} else {
			pct = usage.FiveHour.Utilization
		}
		fmt.Printf("CLAUDE %.0f%%", pct)
	}
}
