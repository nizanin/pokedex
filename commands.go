package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/nizanin/pokedex/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	Next     *string
	Previous *string
	Cache    *pokecache.Cache
	Pokedex  map[string]Pokemon
}

var commands = map[string]cliCommand{}

var cfg = &config{
	Next:     nil,
	Previous: nil,
	Cache:    pokecache.NewCache(5 * time.Second),
	Pokedex:  make(map[string]Pokemon),
}

func init() {
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Show available commands",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of next 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of previous 20 location areas in the Pokemon world",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught pokemon",
			callback:    commandPokedex,
		},
	}
}

func commandExit(conf *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(conf *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage: \n\n")

	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(cfg *config, args []string) error {
	var url string
	if cfg.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area/?limit=20"
	} else {
		url = *cfg.Next
	}

	if data, ok := cfg.Cache.Get(url); ok {
		fmt.Println("Using cache...")
		return printLocations(data, cfg)
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	cfg.Cache.Add(url, data)

	return printLocations(data, cfg)
}

func commandMapB(cfg *config, args []string) error {
	var url string
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	} else {
		url = *cfg.Previous
	}

	if data, ok := cfg.Cache.Get(url); ok {
		fmt.Println("Using cache...")
		return printLocations(data, cfg)
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	cfg.Cache.Add(url, data)

	return printLocations(data, cfg)
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("Podaj nazwę obszaru")
		return nil
	}

	areaName := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + areaName

	if data, ok := cfg.Cache.Get(url); ok {
		fmt.Println("Using cache...")
		return printExplore(data, areaName)
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	cfg.Cache.Add(url, body)

	return printExplore(body, areaName)
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("Podaj nazwę obszaru")
		return nil
	}

	pokemonName := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	if data, ok := cfg.Cache.Get(url); ok {
		fmt.Println("Using cache...")
		return tryCatch(cfg, data)
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	cfg.Cache.Add(url, data)

	return tryCatch(cfg, data)
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("Podaj nazwę pokemona")
		return nil
	}

	name := args[0]

	pokemon, ok := cfg.Pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")

	if len(cfg.Pokedex) == 0 {
		fmt.Println(" (empty)")
		return nil
	}

	var names []string
	for name := range cfg.Pokedex {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		fmt.Println(" -", name)
	}

	return nil
}
