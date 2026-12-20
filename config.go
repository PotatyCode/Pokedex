package main

import ()

type Config struct {
	commands map[string]cliCommand
	mapJson  MapJson
}

func makeConfig() Config {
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
	}
	config.mapJson = getMapJson("https://pokeapi.co/api/v2/location-area/")
	return config
}
