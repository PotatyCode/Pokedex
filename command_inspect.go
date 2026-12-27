package main

import "fmt"

func commandInspect(config *Config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("Please enter a pokemon to inspect")
	}
	pokemon, caught := config.pokidex[args[0]]
	if !caught {
		return fmt.Errorf("pokemon %s not found. Please ensure you have caught this pokemon", args[0])
	}
	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, v := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", v.Stat.Name, v.BaseStat)
	}
	fmt.Println("Types:")
	for _, v := range pokemon.Types {
		fmt.Printf("  - %s\n", v.Type.Name)
	}
	return nil
}
