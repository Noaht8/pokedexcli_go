package main

import (
	"math/rand"
	"time"

	"github.com/Noaht8/pokedexcli_go/internal/pokeapi"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		client:   pokeapi.NewClient(pokeapi.DefaultBaseURL, 5*time.Minute),
		pokedex:  make(map[string]pokeapi.Pokemon),
		roll:     rand.Intn,
	}
	startRepl(cfg)
}
