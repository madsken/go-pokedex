package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "  Hello  World  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Actual lenght not macthing expected: got %v : expected %v", len(actual), len(c.expected))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("word does not match expected word, got %s : expected %s", word, expectedWord)
			}
		}
	}
}

func TestCreateCommand(t *testing.T) {
	actual := createCommands()
	expected := map[string]cliCommand{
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

	for i := range actual {
		if actual[i].name != expected[i].name {
			t.Errorf("name does not match expected, got %s : expected %s", actual[i].name, expected[i].name)
		}
		if actual[i].description != expected[i].description {
			t.Errorf("desacription does not match expected, got %s : expected %s", actual[i].description, expected[i].description)
		}
	}
}
