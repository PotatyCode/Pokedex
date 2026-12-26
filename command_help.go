package main

import "fmt"

func commandHelp(config *Config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, value := range config.commands {
		fmt.Printf("%s: %s\n", value.name, value.description)
	}
	return nil
}
