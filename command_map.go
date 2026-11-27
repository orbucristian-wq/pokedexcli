package main

import "fmt"






func commandMap(cfg *config ) error {
	var x string

	if cfg.Next == "" {
		x = "https://pokeapi.co/api/v2/location-area/?limit=20"
	} else {x = cfg.Next}


	valoare , x1 := getLocation(x)
		if x1 != nil {
	return x1
	}
	cfg.Next = valoare.Next
	cfg.Previous = valoare.Previous


	for i  := range valoare.Results {
		fmt.Println(valoare.Results[i].Name)
	}





	return nil


}




