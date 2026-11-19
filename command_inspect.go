package main

import (
	"fmt"
)

func commandInspect(cfg *config, arg string) error {
	pokemon, ok := cfg.pokedex[arg]

	if !ok {
		return fmt.Errorf("Pokemon does not exist or hasn't been caught!")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("   -%s: %v\n", stat["stat"].(map[string]any)["name"], stat["base_stat"])
	}

	fmt.Println("Types:")
	for _, tipo := range pokemon.Types {
		fmt.Printf("   - %s\n", tipo["type"].(map[string]any)["name"])
	}

	return nil
}
