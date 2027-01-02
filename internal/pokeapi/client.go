// Package pokeapi fetches data from the PokeAPI, with caching.
package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Noaht8/pokedexcli_go/pokecache"
)

// DefaultBaseURL is the real PokeAPI.
const DefaultBaseURL = "https://pokeapi.co/api/v2"

// Client makes cached requests to the PokeAPI.
type Client struct {
	baseURL string
	cache   *pokecache.Cache
	http    *http.Client
}

// NewClient returns a Client. Tests can pass a fake server as baseURL.
func NewClient(baseURL string, cacheInterval time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		cache:   pokecache.NewCache(cacheInterval),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// ListLocations returns a page of areas. A nil pageURL means the first page.
func (c *Client) ListLocations(pageURL *string) (LocationList, error) {
	url := c.baseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}
	var list LocationList
	err := c.get(url, &list)
	return list, err
}

// GetLocation returns one location area.
func (c *Client) GetLocation(name string) (LocationArea, error) {
	var area LocationArea
	err := c.get(c.baseURL+"/location-area/"+name, &area)
	return area, err
}

// GetPokemon returns one Pokemon.
func (c *Client) GetPokemon(name string) (Pokemon, error) {
	var pokemon Pokemon
	err := c.get(c.baseURL+"/pokemon/"+name, &pokemon)
	return pokemon, err
}

// get decodes the response for url into target, using the cache if possible.
func (c *Client) get(url string, target any) error {
	body, cached := c.cache.Get(url)
	if !cached {
		res, err := c.http.Get(url)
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

	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("decoding JSON: %w", err)
	}

	// Only cache successful, valid responses
	if !cached {
		c.cache.Add(url, body)
	}
	return nil
}
