package main

import (
	"math/rand"

	"github.com/madsken/go-pokedex/internal/pokeapi"
)

func CatchPokemon(species pokeapi.PokemonSpecies) bool {
	cr := species.CaptureRate

	n := rand.Intn(256)
	return n <= cr
}
