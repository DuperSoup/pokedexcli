package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/DuperSoup/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous *string
	Cache    *pokecache.Cache
}

var commands map[string]cliCommand

// Initializes the commands map and config to prevent initialization loop with commandHelp
func init() {
	// Initialize commands list
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the next 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas in the Pokemon world if not on the first page",
			callback:    commandMapB,
		},
	}
}

func commandExit(cfpntr *config) error {
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfpntr *config) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Printf("Usage:\n\n")
	for name, cmd := range commands {
		fmt.Printf("%s: %s\n", name, cmd.description)
	}
	return nil
}

type locations struct {
	Count    int     `json:"count"`
	Next     string  `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfpntr *config) error {
	var url string

	if cfpntr.Next != "" {
		url = cfpntr.Next
	} else {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	// Check cache first
	if cachedData, ok := cfpntr.Cache.Get(url); ok {
		return handleLocationsResponse(cfpntr, cachedData)
	}

	// Not cached — make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Error reading response body: %v", err)
	}

	// Store in cache
	cfpntr.Cache.Add(url, body)

	return handleLocationsResponse(cfpntr, body)
}

func commandMapB(cfpntr *config) error {
	// var resp *http.Response
	// var err error

	// if cfpntr.Previous != nil && *cfpntr.Previous != "" {
	// 	resp, err = http.Get(*cfpntr.Previous)
	// } else {
	// 	fmt.Print("you're on the first page")
	// }
	// if err != nil {
	// 	return fmt.Errorf("Error: %v", err)
	// }
	if cfpntr.Previous == nil || *cfpntr.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfpntr.Previous

	// Check cache first
	if cachedData, ok := cfpntr.Cache.Get(url); ok {
		return handleLocationsResponse(cfpntr, cachedData)
	}

	// Not cached — make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Error reading response body: %v", err)
	}

	// Store in cache
	cfpntr.Cache.Add(url, body)

	return handleLocationsResponse(cfpntr, body)
}

// To prevent duplicate JSON requests in map and mapb
func handleLocationsResponse(cfpntr *config, body []byte) error {
	locationsData := locations{}

	if err := json.Unmarshal(body, &locationsData); err != nil {
		return fmt.Errorf("Error unmarshaling JSON: %v", err)
	}

	for _, location := range locationsData.Results {
		fmt.Println(location.Name)
	}

	cfpntr.Next = locationsData.Next
	cfpntr.Previous = locationsData.Previous

	return nil
}
