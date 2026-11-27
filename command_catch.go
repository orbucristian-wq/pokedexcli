package main

import "fmt"
import "net/http"
import "encoding/json"
import "math/rand"


func commandCatch(cfg *config) error {

	if len(cfg.Args) == 0 {
		x := fmt.Errorf("missing pokemon name")
		return x
	}

	pokemonName := cfg.Args[0]

	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	raspuns, eroare := 	http.Get(url)

	if eroare != nil {
		x := fmt.Errorf("Eroare cerere %w" , eroare)
		return x
	}

	defer raspuns.Body.Close()


	decoder := json.NewDecoder(raspuns.Body)

	var data Pokemon


	eroare1 := decoder.Decode(&data)

	if eroare1 != nil {
		x := fmt.Errorf("Eroare: %w", eroare1)
		return x

	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	roll := rand.Intn(100)
	sansa := 100 - (data.BaseExperience / 2)

	if roll < sansa {
		fmt.Println("Pokemon capturat")
		cfg.Pokedex[pokemonName] = data

	} else {fmt.Println("Pokemon evadat")}



	return nil












}
