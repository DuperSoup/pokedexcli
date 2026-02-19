package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

// Initialize seed for math.rand
var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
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
		"explore": {
			name:        "explore",
			description: "Displays a list of all the Pokemon encountered at the provided location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch the pokemon with the name provided",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Displays info on the pokemon with the name provided",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays the names of all caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func commandExit(cfpntr *config, args []string) error {
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfpntr *config, args []string) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Printf("Usage:\n\n")
	for name, cmd := range commands {
		fmt.Printf("%s: %s\n", name, cmd.description)
	}
	return nil
}

func commandMap(cfpntr *config, args []string) error {
	var url string

	if cfpntr.Next != "" {
		url = cfpntr.Next
	} else {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	// Check cache first
	// if cachedData, ok := cfpntr.Cache.Get(url); ok {
	// 	// This prints the location data to the screen
	// 	return handleLocationsResponse(cfpntr, cachedData)
	// }
	//
	// Not cached — make HTTP request
	// resp, err := http.Get(url)
	// if err != nil {
	// 	return fmt.Errorf("Error making request: %v", err)
	// }
	// defer resp.Body.Close()
	//
	// body, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	return fmt.Errorf("Error reading response body: %v", err)
	// }
	//
	// Store in cache
	// cfpntr.Cache.Add(url, body)
	//
	// This prints the location data to the screen
	// return handleLocationsResponse(cfpntr, body)

	locs, err := checkCacheAndGetRequest[locations](cfpntr, url)
	if err != nil {
		return fmt.Errorf("Error getting data from caching or making get request: %v", err)
	}

	for _, location := range locs.Results {
		fmt.Println(location.Name)
	}

	cfpntr.Next = locs.Next
	cfpntr.Previous = locs.Previous

	return nil
}

func commandMapB(cfpntr *config, args []string) error {
	if cfpntr.Previous == nil || *cfpntr.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfpntr.Previous

	// Check cache first
	// if cachedData, ok := cfpntr.Cache.Get(url); ok {
	// 	return handleLocationsResponse(cfpntr, cachedData)
	// }
	//
	// // Not cached — make HTTP request
	// resp, err := http.Get(url)
	// if err != nil {
	// 	return fmt.Errorf("Error making request: %v", err)
	// }
	// defer resp.Body.Close()
	//
	// body, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	return fmt.Errorf("Error reading response body: %v", err)
	// }
	//
	// // Store in cache
	// cfpntr.Cache.Add(url, body)
	//
	// return handleLocationsResponse(cfpntr, body)

	locs, _ := checkCacheAndGetRequest[locations](cfpntr, url)

	for _, location := range locs.Results {
		fmt.Println(location.Name)
	}

	cfpntr.Next = locs.Next
	cfpntr.Previous = locs.Previous

	return nil
}

// To prevent duplicate JSON requests in commands
// func handleLocationsResponse(cfpntr *config, body []byte) error {
// 	locationsData := locations{}
//
// 	if err := json.Unmarshal(body, &locationsData); err != nil {
// 		return fmt.Errorf("Error unmarshaling JSON: %v", err)
// 	}
//
// 	// Need to move these to the commandMap and Mapb functions
// 	for _, location := range locationsData.Results {
// 		fmt.Println(location.Name)
// 	}
//
// 	cfpntr.Next = locationsData.Next
// 	cfpntr.Previous = locationsData.Previous
//
// 	return nil
// }

func commandExplore(cfpntr *config, args []string) error {
	if len(args) <= 1 {
		return fmt.Errorf("please provide a location name after the explore command")
	}

	// Extract the exploration location
	exp_loc := args[1]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", exp_loc)

	area, err := checkCacheAndGetRequest[location_area](cfpntr, url)
	if err != nil {
		return fmt.Errorf("Error getting data from caching or making get request: %v", err)
	}

	fmt.Printf("Exploring %s...\n", exp_loc)
	if len(area.PokemonEncounters) == 0 {
		fmt.Print("No Pokemon are encountered at that location.\n")
		return nil
	}

	// else print list of pokemon
	fmt.Print("Found Pokemon:\n")
	for _, encounter := range area.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfpntr *config, args []string) error {
	if len(args) <= 1 {
		return fmt.Errorf("please provide a pokemon name after the catch command")
	}

	pokeToCatch := args[1]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokeToCatch)

	poke, err := checkCacheAndGetRequest[pokemon](cfpntr, url)
	if err != nil {
		return fmt.Errorf("Error getting data from caching or making get request: %v", err)
	}

	// percent chance to succeed. There is a 100% chance to succeed if BaseExperience is less than 100.
	caught := false
	if poke.BaseExperience <= 100 {
		caught = true // guaranteed to catch
	}

	chanceToCatch := 100.0 / float64(poke.BaseExperience) // between 0 and 1
	if rng.Float64() < chanceToCatch {
		caught = true
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokeToCatch)
	if caught == true {
		fmt.Printf("%s was caught!\n", pokeToCatch)

		// Now add to pokedex
		if _, ok := cfpntr.pokedex[pokeToCatch]; !ok {
			cfpntr.pokedex[pokeToCatch] = poke // Add to pokedex if not present
			fmt.Printf("%s has been added to the Pokedex!\n", pokeToCatch)
		} else {
			fmt.Printf("%s has already been caught!\n", pokeToCatch)
		}

	} else {
		fmt.Printf("%s escaped!\n", pokeToCatch)
	}

	return nil
}

func commandInspect(cfpntr *config, args []string) error {
	if len(args) <= 1 {
		return fmt.Errorf("please provide a pokemon name after the inspect command")
	}
	pokeToInspect := args[1]

	// If not caught pokemon, end command
	if _, ok := cfpntr.pokedex[pokeToInspect]; !ok {
		fmt.Print("you have not caught that pokemon\n")
		return nil
	}

	poke := cfpntr.pokedex[pokeToInspect]

	// Print data for that pokemon
	fmt.Printf("Name: %s\n", poke.Name)
	fmt.Printf("Height: %v\n", poke.Height)
	fmt.Printf("Weight: %v\n", poke.Weight)
	fmt.Print("Stats:\n")
	for _, stat := range poke.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Print("Types:\n")
	for _, pokeType := range poke.Types {
		fmt.Printf("  - %s \n", pokeType.Type.Name)
	}

	return nil
}

func commandPokedex(cfpntr *config, args []string) error {
	fmt.Print("Your Pokedex:\n")
	for poke := range cfpntr.pokedex {
		fmt.Printf(" - %s\n", poke)
	}
	return nil
}
