package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/PenguinKG/pokedex/pokecache"
)

type config struct {
	registry map[string]cliCommand
	next     int
	previous []int
	cache    pokecache.Cache
	pokedex  map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type Location struct {
	Name       string           `json:"name"`
	Encounters []map[string]any `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID     int              `json:"id"`
	Name   string           `json:"name"`
	Exp    int              `json:"base_experience"`
	Height int              `json:"height"`
	Weight int              `json:"weight"`
	Stats  []map[string]any `json:"stats"`
	Types  []map[string]any `json:"types"`
}

func cleanInput(text string) []string {
	stripped := strings.TrimSpace(text)
	lowercased := strings.ToLower(stripped)
	return strings.Split(lowercased, " ")
}

func startRepl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)
	registry := cfg.registry

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		err := scanner.Err()
		if err != nil {
			return err
		}

		input := scanner.Text()
		clean := cleanInput(input)
		arg := ""
		if len(clean) >= 2 {
			arg = clean[1]
		}
		command, ok := registry[clean[0]]
		if ok {
			err := command.callback(cfg, arg)
			if err != nil {
				fmt.Println(err)
			}

		} else {
			fmt.Println("Unknown command")
		}
	}
}
