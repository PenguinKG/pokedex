package main

import (
	"strings"
)

func cleanInput(text string) []string {
	stripped := strings.TrimSpace(text)
	lowercased := strings.ToLower(stripped)
	return strings.Split(lowercased, " ")
}
