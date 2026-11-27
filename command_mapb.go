package main


import "fmt"




func commandMapb(cfg *config) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	pagina , eroare := getLocation(cfg.Previous)

	if eroare != nil {
		return eroare

	}

	for i := range pagina.Results {
		fmt.Println(pagina.Results[i].Name)

	}

	cfg.Next = pagina.Next
	cfg.Previous = pagina.Previous

	return nil




}
