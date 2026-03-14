package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		inputWords := cleanInput(scanner.Text())
		if len(inputWords) == 0 {
			continue
		}

		fmt.Printf("Your command was: %s \n", inputWords[0])
	}
}

func cleanInput(text string) []string {
	words := strings.ToLower(text)
	output := strings.Fields(words)
	return output
}
