package main

import (
	"fmt"
)

func commandHelp(cfg *config, arg string) error {
	if arg != "" {
		command, ok := cfg.registry[arg]
		if !ok {
			fmt.Printf("The %s command does not exist!\n", arg)
		} else {
			fmt.Printf("%s: %s\n", arg, command.description)
		}
	}
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for name, command := range cfg.registry {
		fmt.Printf("%s: %s\n", name, command.description)
	}
	return nil
}
