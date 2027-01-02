package main

import (
	"math/rand"
	"time"
	"fmt"
	"os"

	"github.com/Noaht8/pokedexcli_go/internal/pokeapi"
)

const savePath = "pokedex.json"

func main() {
	pokedex, err := loadPokedex(savePath)
	if err != nil {
		// Stop here so a later save can't overwrite the file
		fmt.Println(err)
		os.Exit(1)
	}

	cfg := &config{
		commands: getCommands(),
		client:   pokeapi.NewClient(pokeapi.DefaultBaseURL, 5*time.Minute),
		pokedex:  pokedex,
		savePath: savePath,
		roll:     rand.Intn,
	}
	startRepl(cfg)
}
