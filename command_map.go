package main

import (
	"fmt"
)

func commandMap(config *Config, args ...string) error {
	if config.currentMapUrl != "https://pokeapi.co/api/v2/location-area/" {
		config.currentMapUrl = *config.mapJson.Next
	}
	var err error
	config.mapJson, err = getMap(config)
	if err != nil {
		return err
	}
	for _, v := range config.mapJson.Results {
		fmt.Println(v.Name)
	}
	if config.mapJson.Next == nil {
		return fmt.Errorf("reached end of map")
	}
	if config.currentMapUrl == "https://pokeapi.co/api/v2/location-area/" {
		config.currentMapUrl = *config.mapJson.Next
	}
	return nil
}

func commandMapB(config *Config, args ...string) error {
	if config.mapJson.Previous == nil {
		return fmt.Errorf("reached start of map")
	}
	config.currentMapUrl = *config.mapJson.Previous
	var err error
	config.mapJson, err = getMap(config)
	if err != nil {
		return err
	}
	for _, v := range config.mapJson.Results {
		fmt.Println(v.Name)
	}
	return nil
}
func getMap(config *Config) (MapJson, error) {
	mapBytes, exists := config.cache.Get(config.currentMapUrl)
	if !exists {
		var err error
		mapBytes, err = getMapJsonBytes(config.currentMapUrl)
		if err != nil {
			return MapJson{}, err
		}
	}
	config.cache.Add(config.currentMapUrl, mapBytes)
	return getMapJsonStruct(mapBytes), nil
}
