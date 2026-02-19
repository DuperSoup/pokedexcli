package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func cleanInput(text string) []string {
	// Trim leading/trailing whitespace
	text = strings.TrimSpace(text)

	// Lowercase the input
	text = strings.ToLower(text)

	// Split on any whitespace (spaces, tabs, newlines, etc.)
	return strings.Fields(text)
}

func checkCacheAndGetRequest[T any](cfpntr *config, url string) (T, error) {
	var structure T

	// Check cache first, if in cache then don't make Get Request
	if cachedData, ok := cfpntr.Cache.Get(url); ok {
		if err := json.Unmarshal(cachedData, &structure); err != nil {
			return structure, fmt.Errorf("Error unmarshaling JSON: %v", err)
		}
		return structure, nil
	}

	// Not cached - make HTTP request
	resp, err := http.Get(url)
	if err != nil {
		return structure, fmt.Errorf("Error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return structure, fmt.Errorf("Error reading response body: %v", err)
	}

	err = json.Unmarshal(body, &structure)
	if err != nil {
		return structure, fmt.Errorf("Error unmarshaling JSON: %v", err)
	}

	// Store in cache
	cfpntr.Cache.Add(url, body)

	return structure, nil
}
