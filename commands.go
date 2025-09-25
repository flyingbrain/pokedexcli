package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	pokerequest "pokedexcli/internal/pokerequest"
)

var pokeApiUrl string = "https://pokeapi.co/api/v2/"
var locs locations
var area LocationArea
var pokemon Pokemon
var pokemons map[string]Pokemon = map[string]Pokemon{}

func commandMap(_ string) error {
	pokemap("forvard")
	return nil
}

func commandMapb(_ string) error {
	pokemap("back")
	return nil
}

func pokemap(direction string) error {
	fullUrl := pokeApiUrl + "/location-area?offset=0&limit=20"
	next := locs.Next

	if direction == "back" {
		next = locs.Previous
	}
	if next != "" {
		fullUrl = next
		locs = locations{}
	}

	pokerequest.GetPocemon(fullUrl, &locs)

	for _, result := range locs.Results {
		fmt.Println(result.Name)
	}

	return nil
}

func commandExit(_ string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ string) error {
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Print("Usage:\n\n")
	for _, command := range supportedCommands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

func commandExplor(name string) error {
	fullUrl := pokeApiUrl + "/location-area/" + name
	pokerequest.GetPocemon(fullUrl, &area)

	for _, pokemon := range area.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}

	return nil
}

func commandCatch(name string) error {
	if _, ok := pokemons[name]; ok {
		fmt.Print("Your pokenmon hate you!\n")
		return nil
	}
	fullUrl := pokeApiUrl + "/pokemon/" + name
	pokerequest.GetPocemon(fullUrl, &pokemon)
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	if pokemon.Name == "" {
		fmt.Print("School first, pokemons after\n")
		return nil
	}

	if roll := rand.Intn(100); roll > 70-(pokemon.BaseExperience/10+1) {
		fmt.Printf("%s was caught!\n", name)
		pokemons[name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

func commandPokedex(_ string) error {
	for _, pokemon := range pokemons {
		fmt.Println(pokemon.Name)
	}
	return nil
}

func commandInspect(name string) error {
	pokemon, ok := pokemons[name]
	if !ok {
		fmt.Print("You don't have such a creature\n")
		return nil
	}

	data := []byte(`{
	"height": 3,
	"weight": 18,
	"stats": [
		{"base_stat": 40, "effort": 0, "stat": {"name": "hp", "url": "url"}},
		{"base_stat": 45, "effort": 0, "stat": {"name": "attack", "url": "url"}},
		{"base_stat": 40, "effort": 0, "stat": {"name": "defense", "url": "url"}},
		{"base_stat": 35, "effort": 0, "stat": {"name": "special-attack", "url": "url"}},
		{"base_stat": 35, "effort": 0, "stat": {"name": "special-defense", "url": "url"}},
		{"base_stat": 56, "effort": 0, "stat": {"name": "speed", "url": "url"}}
	],
	"types": [
		{"slot": 1, "type": {"name": "normal", "url": "url"}},
		{"slot": 2, "type": {"name": "flying", "url": "url"}}
	]
}`)

	if err := json.Unmarshal(data, &pokemon); err != nil {
		panic(err)
	}

	PrintPokemon(pokemon)

	return nil
}

func PrintPokemon(p Pokemon) {
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)

	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
}
