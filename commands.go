package main

import (
	"errors"
	"fmt"
	"os"
)

func inspect(cfg *config) error {
	if cfg.subCommand == nil || *cfg.subCommand == "" {
		return fmt.Errorf("no pokemon specified")
	}

	pokemon, ok := cfg.pokedex[*cfg.subCommand]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pkmnType := range pokemon.Types {
		fmt.Printf(" - %s\n", pkmnType.Type.Name)
	}

	return nil
}

func pokedex(cfg *config) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("No Pokemon are caught")
		return nil
	}

	fmt.Println("Caught Pokemon:")
	for key := range cfg.pokedex {
		fmt.Printf(" - %s\n", key)
	}
	return nil
}

func catch(cfg *config) error {
	if cfg.subCommand == nil || *cfg.subCommand == "" {
		return fmt.Errorf("no pokemon specified")
	}
	pkmnSpecies, err := cfg.pokeapiClient.GetSpecies(cfg.subCommand)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pkmnSpecies.Name)

	if !CatchPokemon(pkmnSpecies) {
		fmt.Printf("%s escaped!\n", pkmnSpecies.Name)
		*cfg.subCommand = ""
		return nil
	}

	pokemon, err := cfg.pokeapiClient.GetPokemon(&pkmnSpecies.Name)
	if err != nil {
		return err
	}

	fmt.Printf("%s was caught!\n", pokemon.Name)

	cfg.pokedex[pokemon.Name] = pokemon
	*cfg.subCommand = ""
	return nil
}

func explore(cfg *config) error {
	if cfg.subCommand == nil || *cfg.subCommand == "" {
		return fmt.Errorf("no area specified")
	}
	locDetail, err := cfg.pokeapiClient.GetLocation(cfg.subCommand)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locDetail.Name)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range locDetail.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	*cfg.subCommand = ""
	return nil
}

func mapf(cfg *config) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocation)
	if err != nil {
		return err
	}

	cfg.nextLocation = &locationsResp.Next
	cfg.prevLocation = &locationsResp.Previous

	for _, location := range locationsResp.Result {
		fmt.Println(location.Name)
	}
	return nil
}

func mapb(cfg *config) error {
	if cfg.prevLocation == nil {
		return errors.New("you're on the first page")
	}

	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.prevLocation)
	if err != nil {
		return err
	}

	cfg.nextLocation = &locationsResp.Next
	cfg.prevLocation = &locationsResp.Previous

	for _, location := range locationsResp.Result {
		fmt.Println(location.Name)
	}
	return nil
}

func exitPokedex(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func printHelp(cfg *config) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}
