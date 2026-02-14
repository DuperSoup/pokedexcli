package main

import (
	"strings"
)

func cleanInput(text string) []string {
	// Trim leading/trailing whitespace
	text = strings.TrimSpace(text)

	// Lowercase the input
	text = strings.ToLower(text)

	// Split on any whitespace (spaces, tabs, newlines, etc.)
	return strings.Fields(text)
}
