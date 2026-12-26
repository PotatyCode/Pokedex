package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config, args ...string) error
}

func cleanInput(text string) []string {
	text = strings.TrimSpace(text)
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func startRepl() {
	config, err := makeConfig()
	if err != nil {
		fmt.Println(err)
	}
	scanner := bufio.NewScanner((os.Stdin))
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			fmt.Println("Unknown command")
			continue
		}
		arguments := input[1:]
		command, exists := config.commands[input[0]]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}
		err := command.callback(&config, arguments...)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println()
	}
}
