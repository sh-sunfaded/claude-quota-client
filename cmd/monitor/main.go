package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sh-sunfaded/claude-quota-client/internal/claude"
	"github.com/sh-sunfaded/claude-quota-client/internal/state"
)

func main() {
	modeFlag := flag.String("mode", "", "Output mode: 5h, 7d, or empty for state-based")
	flag.Parse()

	usage, err := claude.GetUsage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Print("CLAUDE:ERR")
		os.Exit(1)
	}

	mode := *modeFlag
	if mode == "" {
		mode = state.GetMode()
	}

	var pct float64
	switch mode {
	case "7d":
		pct = usage.SevenDay.Utilization
		fmt.Printf("7d %.0f%%", pct)
	case "5h":
		pct = usage.FiveHour.Utilization
		fmt.Printf("5h %.0f%%", pct)
	default:
		pct = usage.FiveHour.Utilization
		fmt.Printf("CLAUDE %.0f%%", pct)
	}
}
