package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.Previous

		// 1. Check the cache first
	body, ok := cfg.cache.Get(url)
	if ok {
		fmt.Println("cache hit:", url) // temporary
	} else {
		fmt.Println("request:", url) // temporary

		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("making request: %w", err)
		}
		defer res.Body.Close()

		if res.StatusCode < 200 || res.StatusCode > 299 {
			return fmt.Errorf("request failed: %s", res.Status)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("reading body: %w", err)
		}
	}

	// 2. Parse (unmarshal) the JSON bytes into the Go struct
	var locationRes LocationAreasRes
	if err := json.Unmarshal(body, &locationRes); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}

	// Cache only after a successful request and decode
	if !ok {
		cfg.cache.Add(url, body)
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
