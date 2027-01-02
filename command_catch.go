package main

import "fmt"

// Raise this to make catching easier
const catchThreshold = 40

// isCaught decides a throw. roll returns a number from 0 to n-1.
func isCaught(baseExperience int, roll func(n int) int) bool {
	return roll(max(baseExperience, 1)) < catchThreshold
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: catch <pokemon>")
	}
	name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, err := cfg.client.GetPokemon(name)
	if err != nil {
		return err
	}

	if !isCaught(pokemon.BaseExperience, cfg.roll) {
		fmt.Printf("%s escaped!\n", name)
		return nil
	}

	fmt.Printf("%s was caught!\n", name)
	cfg.pokedex[pokemon.Name] = pokemon
	return savePokedex(cfg.savePath, cfg.pokedex)
}
