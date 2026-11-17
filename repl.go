package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var suppCommands map[string]cliCommand

func cleanInput(text string) []string {
	stripped := strings.TrimSpace(text)
	lowercased := strings.ToLower(stripped)
	return strings.Split(lowercased, " ")
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	suppCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean := cleanInput(input)
		command, ok := suppCommands[clean[0]]
		if ok {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
