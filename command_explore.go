package main

import (
	"fmt"
)

type Location struct {
	Name string `json:"name"`

	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(config *Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("please provide a location")
	}
	locationIndex, err := findLocation(config, args[0])
	if err != nil {
		return err
	}
	LocationBytes, err := getLocationJsonBytes(config.mapJson.Results[locationIndex].URL)
	locationJsonStruct, err := getLocationJsonStruct(LocationBytes)
	for _, v := range locationJsonStruct.PokemonEncounters {
		fmt.Println(v.Pokemon.Name)
	}
	if err != nil {
		return err
	}

	return nil
}
func findLocation(config *Config, locationName string) (int, error) {
	for i, v := range config.mapJson.Results {
		if v.Name == locationName {
			return i, nil
		}
	}
	return -1, fmt.Errorf("location: %s, not found")
}
