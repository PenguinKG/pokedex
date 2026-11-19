package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func commandExplore(cfg *config, arg string) error {
	if arg == "" {
		return errors.New("No location provided!")
	}

	cache := &cfg.cache

	fullURL := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%v/", arg)
	dat, ok1 := cache.Get(fullURL)
	if !ok1 {
		res, err := http.Get(fullURL)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		dat, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}
	}

	var areas = Response{}
	err := json.Unmarshal(dat, &areas)
	if err != nil {
		return err
	}
	pokeman := areas.Encounters
	if pokeman != nil {
		for i, _ := range pokeman {
			pokemon := pokeman[i]["pokemon"].(map[string]any)
			fmt.Printf("- %s\n", pokemon["name"])
		}
		if !ok1 {
			cache.Add(fullURL, dat)
		}
	}

	return nil
}
