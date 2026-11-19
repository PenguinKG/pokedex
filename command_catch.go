package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

func commandCatch(cfg *config, arg string) error {
	chance := rand.Float32()
	fullURL := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%v/", arg)
	res, err := http.Get(fullURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	var pokemon = Pokemon{}
	err = json.Unmarshal(dat, &pokemon)
	if err != nil {
		return err
	}

	if pokemon.Name == "" {
		return fmt.Errorf("Pokemon does not exist or can't be found!")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", arg)

	realChance := 1.0 - (float32(pokemon.Exp) * 2 / 608 * chance)

	if realChance >= .75 {
		cfg.pokedex[arg] = pokemon
		fmt.Printf("%s was caught!\n", arg)
	} else {
		fmt.Printf("%s escaped!\n", arg)
	}

	return nil
}
