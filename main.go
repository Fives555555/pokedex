package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			inputString := scanner.Text()
			inputWords := cleanInput(inputString)
			fmt.Printf("Your command was: %v \n", inputWords[0])
		}
	}
}
