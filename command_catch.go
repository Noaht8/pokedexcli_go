package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

// Raise this to make catching easier
const catchThreshold = 40

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: catch <pokemon>")
	}
	name := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + name

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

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
	var pokemon Pokemon
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}

	if !ok {
		cfg.cache.Add(url, body)
	}

	// 3. Higher base experience means a lower chance
	// (Intn panics on 0, so use at least 1)
	if rand.Intn(max(pokemon.BaseExperience, 1)) >= catchThreshold {
		fmt.Printf("%s escaped!\n", name)
		return nil
	}

	fmt.Printf("%s was caught!\n", name)
	cfg.pokedex[pokemon.Name] = pokemon
	return nil
}
