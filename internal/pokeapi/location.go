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
