package main

import "fmt"

func commandPokidex(config *Config, args ...string) error {
	fmt.Println("Your Pokidex:")
	for _, value := range config.pokidex {
		fmt.Println(" -", value.Name)
	}
	return nil
}
