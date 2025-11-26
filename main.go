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

	"github.com/gejisikan/Pokedex/internal/pokecache"
	"github.com/gejisikan/Pokedex/internal/pokedex"
	"github.com/gejisikan/Pokedex/internal/types"
)

var API string = "https://pokeapi.co/api/v2/"
var STATUS_AREA string = "location-area/"
var ABILITY string = "pokemon/"
var STATUS_AREA_START string = "?offset=0&==limit=20"
var commandMaps map[string]types.CliCommand
var cache = pokecache.NewCache(300 * time.Second)
var userPokedex = pokedex.NewPokedex()

func commandExit(config *types.Config, options []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *types.Config, options []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, cmd := range commandMaps {
		fmt.Printf("%s: %s\n", cmd.Name, cmd.Description)
	}

	return nil
}

func commandMap(config *types.Config, options []string) error {
	if config.Next == "" {
		fmt.Println("next is not")
		return nil
	}

	var result types.LocationAreafig
	var err error
	if val, isGet := cache.Get(config.Next); isGet {
		result, err = areaToJson(val)
		if err != nil {
			fmt.Print("Json error")
		}
	} else {
		val, err := getUrl(config.Next)
		if err != nil {
			fmt.Print("http error")
		}
		cache.Add(config.Next, val)

		result, err = areaToJson(val)
		if err != nil {
			fmt.Print("Json error")
		}

	}

	config.Next = result.Next
	config.Previous = result.Previous
	for _, area := range result.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandMapb(config *types.Config, options []string) error {
	if config.Previous == "" {
		fmt.Println("previous is not")
		return nil
	}
	var result types.LocationAreafig
	var err error
	if val, isGet := cache.Get(config.Previous); isGet {
		result, err = areaToJson(val)
		if err != nil {
			fmt.Print("Json error")
		}
	} else {
		val, err := getUrl(config.Previous)
		if err != nil {
			fmt.Print("http error")
		}
		cache.Add(config.Previous, val)

		result, err = areaToJson(val)
		if err != nil {
			fmt.Print("Json error")
		}

	}

	config.Next = result.Next
	config.Previous = result.Previous
	for _, area := range result.Results {
		fmt.Println(area.Name)
	}
	return nil
}

func commandExplore(config *types.Config, options []string) error {
	if len(options) <= 1 {
		fmt.Println("Unknown options")
		return nil
	}
	areaUrl := API + STATUS_AREA + options[1]
	areaVal, ok := cache.Get(areaUrl)
	if !ok {
		var err error
		areaVal, err = getUrl(areaUrl)
		if err != nil {
			return err
		}
		cache.Add(areaUrl, areaVal)
	}
	result, err := areaValToJson(areaVal)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, area := range result.PokemonEncounters {
		fmt.Println("- " + area.Pokemon.Name)
	}

	return nil
}

func commandCatch(config *types.Config, options []string) error {
	if len(options) <= 1 {
		fmt.Println("Unknown options")
		return nil
	}
	url := API + ABILITY + options[1]
	fmt.Printf("Throwing a Pokeball at %s...\n", options[1])
	var reslut []byte
	if pokemonGetVal, ok := cache.Get(url); ok {
		reslut = pokemonGetVal
	} else {
		urlBody, err := getUrl(url)
		if err != nil {
			return err
		}
		cache.Add(url, urlBody)
		reslut = urlBody
	}

	pokemonVal, err := pokemonValToJson(reslut)
	if err != nil {
		return err
	}
	point := rand.Intn(pokemonVal.BaseExperience)
	if point >= pokemonVal.BaseExperience/2 {
		fmt.Printf("%s was caught!\n", options[1])
		userPokedex.AddPokedex(options[1], pokemonVal)
	} else {
		fmt.Printf("%s escaped!\n", options[1])
	}

	return nil
}

func commandInspect(config *types.Config, options []string) error {
	if len(options) <= 1 {
		fmt.Println("Unknown options")
		return nil
	}
	var reslut types.Pokemon
	if pokemonGetVal, ok := userPokedex.GetPokedex(options[1]); ok {
		reslut = pokemonGetVal
	} else {
		fmt.Println("you have not caught that pokemon")
	}
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n",
		reslut.Name,
		reslut.Height,
		reslut.Weight)
	fmt.Println("Stats:")
	for _, val := range reslut.Stats {
		fmt.Printf("- %s : %d\n", val.Stat.Name, val.BaseStat)
	}
	fmt.Println("Types:")
	for _, val := range reslut.Types {
		fmt.Printf("- %s\n", val.Type.Name)
	}
	return nil
}

func commandPokedex(config *types.Config, options []string) error {
	fmt.Println("Your Pokedex:")
	for key := range userPokedex.Pokedex {
		fmt.Printf("- %s\n", key)
	}
	return nil
}

func main() {
	fullUrl := API + STATUS_AREA + STATUS_AREA_START
	config := types.Config{}
	config.Next = fullUrl

	commandMaps = map[string]types.CliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Displays a help message",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "Displays the names of 20 location areas",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Displays the previous 20 locations. ",
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore",
			Description: "see a list of all the Pokémon located there. ",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "atch some pokemon!. ",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "cat user Pokedex",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "cat atch some pokemon list",
			Callback:    commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex >")
		if scanner.Scan() {
			strList := cleanInput(scanner.Text())
			cmd, ok := commandMaps[strList[0]]
			if ok {
				err := cmd.Callback(&config, strList)
				if err != nil {
					fmt.Printf("system error %v\n", err)
				}
			} else {
				fmt.Println("Unknown command")
				continue
			}
		}

	}

}

func getUrl(url string) ([]byte, error) {
	result := []byte{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return result, fmt.Errorf("http link to request error %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return result, fmt.Errorf("http link to request error %w", err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return result, fmt.Errorf("res error %w", err)
	}

	return body, nil

}

func areaToJson(val []byte) (types.LocationAreafig, error) {
	result := types.LocationAreafig{}
	err := json.Unmarshal(val, &result)
	if err != nil {
		return result, fmt.Errorf("json error, %w", err)
	}
	return result, nil

}

func areaValToJson(val []byte) (types.LocationAreaResourcefig, error) {
	result := types.LocationAreaResourcefig{}
	err := json.Unmarshal(val, &result)
	if err != nil {
		return result, fmt.Errorf("json error, %w", err)
	}
	return result, nil

}

func pokemonValToJson(val []byte) (types.Pokemon, error) {
	result := types.Pokemon{}
	err := json.Unmarshal(val, &result)
	if err != nil {
		return result, fmt.Errorf("json error, %w", err)
	}
	return result, nil

}
