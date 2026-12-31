package main

import (
	"bufio"
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var commands = map[string]cliCommand{
    "exit": {
        name:        "exit",
        description: "Exit the Pokedex",
        callback:    commandExit,
    },
    "help": {
	name: "help",
	description: "Help for Pokedex",
	callback: commandHelp,
    },
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := scanner.Text()
		if len(words) == 0 {
			continue
		}
		if _, ok := commands[words]; !ok {
			fmt.Println("Unknown command")
		}

		for key, _ := range commands {
			if key == words {
				commands[key].callback()
			}
		}


	}
}
