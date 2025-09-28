package main

import (
	"time"

	"github.com/madsken/go-pokedex/internal/pokeapi"
)

func main() {
	client := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeapiClient: client,
		pokedex:       make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
