package main

import "fmt"

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	return showLocations(cfg, cfg.Previous)
}
