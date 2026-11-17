package main

import (
	"fmt"
)

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n")
	for name, command := range cfg.registry {
		fmt.Printf("%s: %s\n", name, command.description)
	}
	return nil
}
