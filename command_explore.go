package main

import "errors"

import "net/http"

import "fmt"


import "encoding/json"





type ExploreResponse struct {
	PokemonEncounters []struct{
		Pokemon struct{
			Name string
		}

	} `json:"pokemon_encounters"`


}









func commandExplore(cfg *config) error {







	if len(cfg.Args) == 0 {
		x := errors.New("missing location area")
		return x
	}


	area := cfg.Args[0]

	url := "https://pokeapi.co/api/v2/location-area/" + area

	raspuns , err1 := http.Get(url)

	if err1 != nil {
		x := errors.New("Eroare retea")
		return x
	}

	defer raspuns.Body.Close()

	x2 := raspuns.StatusCode

	if x2 != http.StatusOK {
		x := fmt.Errorf("Eroarea: %d", x2)
		return x
	}

	decoder := json.NewDecoder(raspuns.Body)

	var data ExploreResponse

	err2 := decoder.Decode(&data)

	if err2 !=nil {

		return err2
	}



	for _ , y := range data.PokemonEncounters {
		fmt.Println(y.Pokemon.Name)

	}








	return nil
}
