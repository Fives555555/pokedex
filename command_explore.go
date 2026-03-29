package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, area []string) error {
	if len(area) != 1 {
		return errors.New("No area given")
	}

	resp, err := cfg.pokeapiClient.GetLocation(area[0])
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s...\n", area[0])
	fmt.Println("Found Pokemon: ")
	for _, ar := range resp.PokemonEncounters {
		fmt.Printf(" - %s\n", ar.Pokemon.Name)
	}

	return nil
}
