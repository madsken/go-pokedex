package main

import (
	"errors"
	"fmt"
	"os"
)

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
