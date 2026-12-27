package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	PastTypes []any `json:"past_types"`
}

func commandCatch(config *Config, args ...string) error {
	catchRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	pokemon, err := getPokemonResponse(config, args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	if catchRand.Intn(100) < catchChance(pokemon.BaseExperience) {
		config.pokidex[args[0]] = pokemon
		fmt.Printf("%s was caught!\n", pokemon.Name)
		return nil
	}
	fmt.Printf("%s escaped!\n", pokemon.Name)
	return nil
}
func catchChance(baseExperience int) int {
	if baseExperience <= 0 {
		return 90
	}
	chance := 100 - (baseExperience / 3)
	if chance < 20 {
		return 20
	}
	if chance > 90 {
		return 90
	}
	return chance
}
func getPokemonResponse(config *Config, name string) (Pokemon, error) {
	pokemon := Pokemon{}
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", name)
	pokemonResponse, cached := config.cache.Get(url)
	if !cached {
		var err error
		pokemonResponse, err = getResponse(url)
		if err != nil {
			return pokemon, err
		}
	}
	err := json.Unmarshal(pokemonResponse, &pokemon)
	if err != nil {
		return pokemon, err
	}
	if pokemon.ID == 0 {
		return pokemon, fmt.Errorf("pokemon: %s not found", name)
	}
	return pokemon, nil
}
