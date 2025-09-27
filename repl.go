package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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
			command.callback()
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
	}

	return cmds
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}
