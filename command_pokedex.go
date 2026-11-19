package main

import (
	"fmt"
)

func commandPokedex(cfg *config, _ string) error {

	if len(cfg.pokedex) == 0 {
		return fmt.Errorf("You haven't caught any Pokemon yet!")
	}

	fmt.Println("Your Pokedex:")
	for pokemon, _ := range cfg.pokedex {
		fmt.Printf(" - %s\n", pokemon)
	}

	return nil
}
