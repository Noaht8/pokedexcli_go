package main

import (
	"time"

	"github.com/Noaht8/pokedexcli_go/pokecache"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		cache: pokecache.NewCache(5 * time.Minute),
	}
	startRepl(cfg)
}
