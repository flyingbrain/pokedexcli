package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(_ string) error
}

var supportedCommands map[string]cliCommand

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	supportedCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Return list of locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Return list of previous locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Return pokemons list for location",
			callback:    commandExplor,
		},
		"catch": {
			name:        "catch",
			description: "Catch the pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Retrun data of avalible pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List of all your pokemons",
			callback:    commandPokedex,
		},
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		commands := cleanInputs(scanner.Text())
		if cli, ok := supportedCommands[commands[0]]; ok {
			if len(commands) > 1 {
				cli.callback(commands[1])
			} else {
				cli.callback("")
			}
		} else {
			fmt.Print("Unknown command\n")
		}
	}

}

func cleanInputs(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
