package main

import "fmt"










func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!\n\nUsage:")
	for key , value  := range cfg.commands {
		fmt.Printf("%s: %s\n", key, value.description)


	}
	return nil
}
