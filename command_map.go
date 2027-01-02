package main

import "fmt"

func commandMap(cfg *config, args ...string) error {
	return showLocations(cfg, cfg.Next)
}

func showLocations(cfg *config, pageURL *string) error {
	list, err := cfg.client.ListLocations(pageURL)
	if err != nil {
		return err
	}

	// Save for the next call
	cfg.Next = list.Next
	cfg.Previous = list.Previous

	for _, loc := range list.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
