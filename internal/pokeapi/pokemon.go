package pokeapi

//Need pokemon species
//capture-rate

type Pokemon struct {
	Name   string        `json:"name"`
	Height int           `json:"height"`
	Weight int           `json:"weight"`
	Types  []PokemonType `json:"types"`
	Stats  []PokemonStat `json:"stats"`
}

type PokemonType struct {
	Slot int `json:"slot"`
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
}

type PokemonStat struct {
	BaseStat int `json:"base_stat"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type PokemonSpecies struct {
	Name        string `json:"name"`
	CaptureRate int    `json:"capture_rate"`
}
