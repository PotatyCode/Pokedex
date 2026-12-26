package main

import (
	"encoding/json"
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
	LocationURL, err := findLocationURL(config, args[0])
	if err != nil {
		return err
	}
	locationJsonStruct, err := getLocation(config, LocationURL)
	if err != nil {
		return err
	}
	for _, v := range locationJsonStruct.PokemonEncounters {
		fmt.Println(v.Pokemon.Name)
	}
	return nil
}
func findLocationURL(config *Config, locationName string) (string, error) {
	for _, v := range config.mapJson.Results {
		if v.Name == locationName {
			return v.URL, nil
		}
	}
	return "", fmt.Errorf("location: %s, not found", locationName)
}
func getLocation(config *Config, locationURL string) (Location, error) {
	locationBytes, exists := config.cache.Get(locationURL)
	if !exists {
		var err error
		locationBytes, err = getLocationBytes(locationURL)
		if err != nil {
			return Location{}, err
		}
	}
	config.cache.Add(locationURL, locationBytes)
	locationStruct, err := getLocationJsonStruct(locationBytes)
	if err != nil {
		return locationStruct, err
	}
	return locationStruct, nil

}
func getLocationJsonStruct(locationJsonBytes []byte) (Location, error) {
	locationJsonStruct := Location{}
	err := json.Unmarshal(locationJsonBytes, &locationJsonStruct)
	if err != nil {
		return locationJsonStruct, err
	}
	return locationJsonStruct, nil
}
