package main

import (
	"bufio"
	"fmt"
	"strings"
	"os"
)

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)

	words := strings.Fields(lowered)

	return words
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for ; ; {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		words := cleanInput(input)

		if len(words) == 0 {
			continue
		}


		fmt.Printf("Your command was: %v\n", words[0])
	}
}
