package state

import (
	"os"
)

const stateFile = "/tmp/claude-quota-mode"

// GetMode returns the current display mode ("5h" or "7d")
func GetMode() string {
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return "5h" // default
	}
	mode := string(data)
	if mode != "5h" && mode != "7d" {
		return "5h"
	}
	return mode
}

// Toggle switches between "5h" and "7d" modes and returns the new mode
func Toggle() string {
	current := GetMode()
	next := "7d"
	if current == "7d" {
		next = "5h"
	}
	_ = os.WriteFile(stateFile, []byte(next), 0644)
	return next
}
