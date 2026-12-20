package main

import "fmt"

func commandMap(config *Config) error {
	for _, v := range config.mapJson.Results {
		fmt.Println(v.Name)
	}
	if config.mapJson.Next == nil {
		return fmt.Errorf("reached end of map")
	}
	config.mapJson = getMapJson(*config.mapJson.Next)
	return nil
}

func commandMapB(config *Config) error {
	for _, v := range config.mapJson.Results {
		fmt.Println(v.Name)
	}
	if config.mapJson.Previous == nil {
		return fmt.Errorf("at start of map")
	}
	config.mapJson = getMapJson(*config.mapJson.Previous)
	return nil
}
