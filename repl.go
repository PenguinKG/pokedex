package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	stripped := strings.TrimSpace(text)
	lowercased := strings.ToLower(stripped)
	return strings.Split(lowercased, " ")
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean := cleanInput(input)
		fmt.Printf("Your command was: %s\n", clean[0])
	}
}
