package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMap(cfg *config, _ string) error {
	next := cfg.next
	cache := &cfg.cache

	for i := 1; i <= 20; next++ {
		fullURL := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%v/", next)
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

		var areas = Location{}
		err := json.Unmarshal(dat, &areas)
		if err != nil {
			return err
		}
		name := areas.Name
		if name != "" {
			fmt.Printf("%s\n", name)
			i++
			if !ok1 {
				cache.Add(fullURL, dat)
			}
		}
	}

	cfg.previous = append(cfg.previous, cfg.next)
	cfg.next = next + 1

	return nil
}
