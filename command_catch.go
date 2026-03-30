package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, area []string) error {
	if len(area) != 1 {
		return errors.New("Must provide a Pokemon name")
	}

	pokemon, err := cfg.pokeapiClient.GetPokemon(area[0])
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", area[0])

	check := rand.Intn(pokemon.BaseExperience)
	if check < 40 {
		fmt.Printf("%s was caught!\n", area[0])
		cfg.caughtPokemon[pokemon.Name] = pokemon
		fmt.Println("You may now inspect it with the inspect command.")
		return nil
	}
	fmt.Printf("%s escaped!\n", area[0])

	return nil
}
