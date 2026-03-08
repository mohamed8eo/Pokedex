package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/mohamed8eo/PokedexInGo/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(args []string) error
}

type pokedexLocation struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type locationResponse struct {
	Count    int               `json:"count"`
	Next     string            `json:"next"`
	Previous string            `json:"previous"`
	Results  []pokedexLocation `json:"results"`
}

type LocationAreaResponse struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type PokemonData struct {
	Name           string         `json:"name"`
	Height         int            `json:"height"`
	Weight         int            `json:"weight"`
	Stats          []PokemonStats `json:"Stats"`
	Types          []PokemonTypes `json:"types"`
	BaseExperience int            `json:"base_experience"`
}
type PokemonStats struct {
	BaseStat int  `json:"base_stat"`
	Effort   int  `json:"effort"`
	Stat     Stat `json:"stat"`
}
type Stat struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}
type PokemonTypes struct {
	Slot int  `json:"slot"`
	Type Type `json:"type"`
}
type Type struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

var (
	commandRegister map[string]cliCommand
	pokemonData     = make(map[string]PokemonData)
	allPokemon      = make([]string,0)
)

var (
	nextURL = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	prevURL string
	cach    = pokecache.NewCache(5 * time.Second)
)

func init() {
	commandRegister = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Show help menu",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous 20 location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "explore <area_name> - List all Pokemon in a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catch <Pokemon_name>",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect <Pokemon_name>, You must to be Catch it before inspect",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "pokedx ,You must to have Pockemon first",
			callback:    commmandPokedex,
		},
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Pokedex > ")

	for scanner.Scan() {

		input := cleanInput(scanner.Text())

		if len(input) == 0 {
			fmt.Print("Pokedex > ")
			continue
		}

		cmdName := input[0]

		cmd, exists := commandRegister[cmdName]

		if !exists {
			fmt.Println("Unknown command")
			fmt.Print("Pokedex > ")
			continue
		}

		if err := cmd.callback(input); err != nil {
			fmt.Println("Error:", err)
		}

		fmt.Print("Pokedex > ")
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}

func commandExit(args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range commandRegister {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap(args []string) error {
	if nextURL == "" {
		return fmt.Errorf("no more locations")
	}

	var body []byte
	var ok bool

	body, ok = cach.Get(nextURL)

	if !ok {
		res, err := http.Get(nextURL)
		if err != nil {
			return err
		}

		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("bad response: %s", res.Status)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cach.Add(nextURL, body)
	}

	var data locationResponse

	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	nextURL = data.Next
	prevURL = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(args []string) error {
	if prevURL == "" {
		return fmt.Errorf("you are on the first page")
	}

	var body []byte
	var ok bool

	body, ok = cach.Get(prevURL)
	if !ok {
		res, err := http.Get(prevURL)
		if err != nil {
			return err
		}

		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("bad response: %s", res.Status)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cach.Add(prevURL, body)
	}

	var data locationResponse

	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	nextURL = data.Next
	prevURL = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: explore <area_name>")
	}

	area := args[1]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", area)

	res, err := http.Get(url)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	var data LocationAreaResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil
	}

	for _, pok := range data.PokemonEncounters {
		fmt.Println(pok.Pokemon.Name)
	}

	return nil
}

func commandCatch(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: explore <area_name>")
	}
	pokemonName := args[1]
	fmt.Printf("Throwing a Pokeball at %v...\n", pokemonName)

	//Check if it exist on the Map 
	if _,ok := pokemonData[pokemonName]; ok {
		return fmt.Errorf( "Pockemon %v is Already been Catch", pokemonName)
	}

	random := rand.Intn(100)
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%v", pokemonName)
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var data PokemonData
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return err
	}
	difficulty := data.BaseExperience / 2

	if random > difficulty {
		fmt.Printf("%v was caught!\n", pokemonName)
		fmt.Printf("You may now inspect it with the inspect command.\n")
		pokemonData[pokemonName] = PokemonData{
			Name:           data.Name,
			Height:         data.Height,
			Weight:         data.Weight,
			Stats:          data.Stats,
			Types:          data.Types,
			BaseExperience: data.BaseExperience,
		}
		allPokemon = append(allPokemon, data.Name)

	} else {
		fmt.Printf("%v escaped!\n", pokemonName)
	}
	return nil
}

func commandInspect(args []string) error {
	data, ok := pokemonData[args[1]]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Println(formatPokemon(data))

	return nil
}

func commmandPokedex(args []string) error {
	if len(allPokemon) == 0 {
		return fmt.Errorf("You Must Catch Pokemon First use catch <pokemon_name>")
	}
	fmt.Println("Your Pokedex:")
	for _, pok := range allPokemon {
		fmt.Printf("  - %v\n", pok)
	}
	return nil
}

func formatPokemon(p PokemonData) string {
	result := fmt.Sprintf(
		"Name: %s\nHeight: %d\nWeight: %d\nStats:\n",
		p.Name, p.Height, p.Weight,
	)

	// Add each stat
	for _, s := range p.Stats {
		result += fmt.Sprintf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	// Add types
	result += "Types:\n"
	for _, t := range p.Types {
		result += fmt.Sprintf("  - %s\n", t.Type.Name)
	}

	return result
}
