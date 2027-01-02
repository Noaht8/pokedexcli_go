package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/Noaht8/pokedexcli_go/internal/pokeapi"
)

// loadPokedex reads the saved Pokedex. A missing file gives an empty one.
func loadPokedex(path string) (map[string]pokeapi.Pokemon, error) {
	pokedex := make(map[string]pokeapi.Pokemon)

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return pokedex, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading pokedex: %w", err)
	}

	if err := json.Unmarshal(data, &pokedex); err != nil {
		return nil, fmt.Errorf("decoding %s: %w", path, err)
	}
	return pokedex, nil
}

// savePokedex writes to a temporary file first, then renames it,
// so a crash is less likely to leave a half-written save.
func savePokedex(path string, pokedex map[string]pokeapi.Pokemon) error {
	data, err := json.MarshalIndent(pokedex, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding pokedex: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("writing pokedex: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("saving pokedex: %w", err)
	}
	return nil
}
