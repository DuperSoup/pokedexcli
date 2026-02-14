package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/DuperSoup/pokedexcli/internal/pokecache"
)

func main() {
	// Initialize config with cache
	cfg := &config{
		Cache: pokecache.NewCache(5 * time.Second),
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		// Scan reads up to a newline
		if scanner.Scan() {
			input := scanner.Text() // the line the user typed
			clean_input := cleanInput(input)
			first_word := clean_input[0]
			// fmt.Printf("Your command was: %s\n", first_word)

			// Always check for errors
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}

			cmd, ok := commands[first_word]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}

			if err := cmd.callback(cfg); err != nil {
				fmt.Println("Error:", err)
			}

		}
	}
}
