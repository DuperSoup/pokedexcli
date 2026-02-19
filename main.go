package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/DuperSoup/pokedexcli/internal/pokecache"
)

func main() {
	// Initialize config with cache and pokedex
	cfg := &config{
		Cache:   pokecache.NewCache(5 * time.Second),
		pokedex: make(map[string]pokemon),
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")

		// Scan reads up to a newline
		if scanner.Scan() {
			input := scanner.Text() // the line the user typed
			args := cleanInput(input)
			// First word of input is the command, the following words are the arguements
			first_word := args[0]

			// Always check for errors
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}

			cmd, ok := commands[first_word]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}

			// The command is actually performed right here
			err := cmd.callback(cfg, args)
			if err != nil {
				fmt.Println("Error:", err)
			}

		}
	}
}
