package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/madsken/go-pokedex/internal/pokeapi"
)

var allCommandsGlobal map[string]cliCommand

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	allCommandsGlobal = createCommands()

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			fmt.Println("No command given...")
			continue
		}

		if command, ok := allCommandsGlobal[words[0]]; !ok {
			fmt.Println("Unknown command...")
		} else {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}

func exitPokedex() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func printHelp() error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range allCommandsGlobal {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

func cmdMap() error {
	locations, err := pokeapi.GetMaps()
	if err != nil {
		return err
	}
	for _, location := range locations.Result {
		fmt.Println(location.Name)
	}
	return nil
}

func cmdMapb() error {
	locations, err := pokeapi.GetMapsb()
	if err != nil {
		return err
	}
	for _, location := range locations.Result {
		fmt.Println(location.Name)
	}
	return nil
}

func createCommands() map[string]cliCommand {
	cmds := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    exitPokedex,
		},
		"help": {
			name:        "help",
			description: "Display help message",
			callback:    printHelp,
		},
		"map": {
			name:        "map",
			description: "display the next 20 locations",
			callback:    cmdMap,
		},
		"mapb": {
			name:        "mapb",
			description: "display the previous 20 locations",
			callback:    cmdMapb,
		},
	}

	return cmds
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}
