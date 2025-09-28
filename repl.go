package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/madsken/go-pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient *pokeapi.Client
	nextLocation  *string
	prevLocation  *string
	subCommand    *string
	pokedex       map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			fmt.Println("No command given...")
			continue
		}

		command, ok := getCommands()[words[0]]
		if !ok {
			fmt.Println("Unknown command...")
			continue
		}

		if len(words) > 1 {
			cfg.subCommand = &words[1]
		}
		err := command.callback(cfg)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Display help message",
			callback:    printHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    mapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    mapb,
		},
		"explore": {
			name:        "explore [location]",
			description: "Displays available pokemon at given location",
			callback:    explore,
		},
		"catch": {
			name:        "catch [pokemon]",
			description: "Throw a Pokeball at the Pokemon, trying to catch it",
			callback:    catch,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught pokemon",
			callback:    pokedex,
		},
		"inspect": {
			name:        "inspect [pokemon]",
			description: "Get information on caught pokemon",
			callback:    inspect,
		},
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    exitPokedex,
		},
	}
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}
