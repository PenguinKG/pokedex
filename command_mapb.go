package main

import (
	"fmt"
)

func commandMapb(cfg *config, _ string) error {
	if len(cfg.previous) == 0 || len(cfg.previous) == 1 {
		fmt.Println("you're on the first page")
		return nil
	}

	cfg.next = cfg.previous[len(cfg.previous)-2]
	cfg.previous = cfg.previous[:len(cfg.previous)-2]

	return commandMap(cfg, "")
}
