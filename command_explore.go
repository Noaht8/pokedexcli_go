package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationAreaRes struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}


func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: explore <location-area>")
	}
	name := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + name

	// 1. Check the cache first
	body, ok := cfg.cache.Get(url)
	if !ok {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("making request: %w", err)
		}
		defer res.Body.Close()

		if res.StatusCode < 200 || res.StatusCode > 299 {
			return fmt.Errorf("request failed: %s", res.Status)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("reading body: %w", err)
		}
	}

	// 2. Parse the JSON
	var area LocationAreaRes
	if err := json.Unmarshal(body, &area); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}

	if !ok {
		cfg.cache.Add(url, body)
	}

	// 3. Print the Pokemon names
	fmt.Printf("Exploring %s...\n", name)
	fmt.Println("Found Pokemon:")
	for _, encounter := range area.PokemonEncounters {
		fmt.Println(" -", encounter.Pokemon.Name)
	}
	return nil
}
