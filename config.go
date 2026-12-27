package main

import (
	"fmt"
	"time"

	"github.com/PotatyCode/pokidex/internal/pokecache"
)

type Config struct {
	commands      map[string]cliCommand
	cache         *pokecache.Cache
	mapJson       MapJson
	currentMapUrl string
	pokidex       map[string]Pokemon
}

func makeConfig() (Config, error) {
	var config Config
	config.commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "displays the names of 20 location areas in the Pokemon world. Each subsequent call to map displays the next 20 locations.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "displays the names of 20 location areas in the Pokemon world. Each subsequent call displays the 20 previous locations.",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "lists all pokemon in a given location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catches a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "lists details of caught pokemon",
			callback:    commandInspect,
		},
		"pokidex": {
			name:        "pokidex",
			description: "lists all currently caught pokemon",
			callback:    commandPokidex,
		},
	}
	config.pokidex = make(map[string]Pokemon)
	config.cache = pokecache.NewCache(5 * time.Minute)
	config.currentMapUrl = "https://pokeapi.co/api/v2/location-area/"
	var err error
	config.mapJson, err = getMap(&config)
	if err != nil {
		fmt.Println("Failed to init pokidex:", err)
	}
	return config, nil
}
