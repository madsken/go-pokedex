package pokeapi

type RespLocations struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Result   []RespLocation `json:"results"`
}

type RespLocation struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type RespLocationDetail struct {
	Name              string                   `json:"name"`
	PokemonEncounters []RespLocationEncounters `json:"pokemon_encounters"`
}

type RespLocationEncounters struct {
	Pokemon RespLocationPokemon `json:"pokemon"`
}

type RespLocationPokemon struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}
