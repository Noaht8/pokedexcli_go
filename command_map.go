package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type LocationAreasRes struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {

	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.Next != nil {
		url = *cfg.Next
	}

	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Error making request:", err)
		return err
	}
	defer res.Body.Close()

	// 1. Read the raw JSON bytes from the response body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading body:", err)
		return err
	}

	// 2. Parse (unmarshal) the JSON bytes into the Go struct
	var locationRes LocationAreasRes
	err = json.Unmarshal(body, &locationRes)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return err
	}

	// Save for the next call
	cfg.Next = locationRes.Next
	cfg.Previous = locationRes.Previous

	// 3. Loop through the slice and print only the location names
	for _, loc := range locationRes.Results {
		fmt.Println(loc.Name)
	}

	return nil

}
