package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		command := cleanInput(scanner.Text())
		if len(command) == 0 {
			fmt.Println("No command given...")
			continue
		}

		fmt.Println("Your command was:", command[0])
	}

}
