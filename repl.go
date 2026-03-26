package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
)

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

func cleanInput(text string) []string {
	words := strings.Fields(text)

	for i, word := range words {
		words[i] = strings.ToLower(word)
	}

	return words
}

func printLocations(body []byte, cfg *config) error {
	var data LocationAreaResponse

	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	for _, area := range data.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = data.Next
	cfg.Previous = data.Previous

	return nil
}

type LocationAreaDetail struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func printExplore(body []byte, areaName string) error {
	var data LocationAreaDetail

	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", areaName)
	fmt.Println("Found Pokemon:")

	for _, enc := range data.PokemonEncounters {
		fmt.Println(" -", enc.Pokemon.Name)
	}

	return nil
}

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func tryCatch(cfg *config, body []byte) error {
	var p Pokemon

	if err := json.Unmarshal(body, &p); err != nil {
		return err
	}

	chance := 100 - p.BaseExperience
	if chance < 10 {
		chance = 10 // minimalna szansa
	}

	roll := rand.Intn(100)

	if roll < chance {
		fmt.Printf("%s was caught!\n", p.Name)
		cfg.Pokedex[p.Name] = p
	} else {
		fmt.Printf("%s escaped!\n", p.Name)
	}

	return nil
}
