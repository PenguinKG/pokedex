package main

import (
	"time"

	"github.com/PenguinKG/pokedex/pokecache"
)

func main() {
	cfg := config{
		registry: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the pokedex",
				callback:    commandExit,
			},
			"explore": {
				name:        "explore",
				description: "Explore a given location",
				callback:    commandExplore,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Displays the next 20 locations",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the previous 20 locations",
				callback:    commandMapb,
			},
		},
		next:     1,
		previous: []int{},
		cache:    pokecache.NewCache(5 * time.Minute),
	}
	startRepl(&cfg)
}
