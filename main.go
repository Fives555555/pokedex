package main

import (
	"time"

	"github.com/Fives555555/pokedexcli/internal/pokeapi"
	// "github.com/Fives555555/pokedexcli/internal/pokecache"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeapiClient: pokeClient,
		caughtPokemon: make(map[string]pokeapi.RespPokemonInfo),
	}
	startRepl(cfg)
}
