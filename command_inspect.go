package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, area []string) error {
	if len(area) != 1 {
		return errors.New("Must provide a Pokemon name")
	}

	pokemon, exists := cfg.caughtPokemon[area[0]]
	if !exists {
		return errors.New("Pokemon not caught")
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats: ")
	for _, st := range pokemon.Stats {
		fmt.Printf(" -%s: %d\n", st.Stat.Name, st.BaseStat)
	}
	fmt.Println(("Types: "))
	for _, tp := range pokemon.Types {
		fmt.Printf(" - %s\n", tp.Type.Name)
	}

	return nil
}
