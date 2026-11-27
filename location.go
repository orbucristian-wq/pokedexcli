package main


import "net/http"
import "fmt"
import "encoding/json"


type LocationArea struct {
	Name string
	Url string
}


type LocationAreaResponse struct {
	Count int
	Next string
	Previous  string
	Results []LocationArea
}


func getLocation(url string ) (LocationAreaResponse,  error) {
	raspuns , err0 := http.Get(url)
	if err0 != nil {
		x := fmt.Errorf("Eroare: %w", err0 )
		return LocationAreaResponse{} , x

	}

	defer raspuns.Body.Close()

	jsonDecoder := json.NewDecoder(raspuns.Body)

	var data LocationAreaResponse

	err1 := jsonDecoder.Decode(&data)

	if err1 != nil {
		return LocationAreaResponse{} , err1
	}




	return data ,nil


}













