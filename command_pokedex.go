package main

import (
	"fmt"
)

func commandPokedex(cfg *config, area []string) error {
	pokedex := cfg.caughtPokemon
	fmt.Println("Your Pokedex:")
	for _, p := range pokedex {
		fmt.Printf(" - %s\n", p.Name)
	}
	return nil
}
