package main

import (
	"fmt"
)

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n")
	for name, command := range suppCommands {
		fmt.Printf("%s: %s\n", name, command.description)
	}
	return nil
}
