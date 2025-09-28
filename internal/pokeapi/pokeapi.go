package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// TODO: Need serious refactor
const (
	baseURL = "https://pokeapi.co/api/v2"
)

func (c *Client) ListLocations(pageURL *string) (RespLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	//Check cache
	if value, ok := c.cache.Get(url); ok {
		locationsResp := RespLocations{}
		err := json.Unmarshal(value, &locationsResp)
		if err != nil {
			return RespLocations{}, err
		}
		return locationsResp, nil
	}

	//Create request
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocations{}, nil
	}

	//Send request
	response, err := c.httpClient.Do(request)
	if err != nil {
		return RespLocations{}, nil
	}
	defer response.Body.Close()

	//Parse response body to bytes
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return RespLocations{}, err
	}

	//Unpack data
	locationsResp := RespLocations{}
	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespLocations{}, err
	}
	c.cache.Add(url, data)

	return locationsResp, nil
}

func (c *Client) GetLocation(location *string) (RespLocationDetail, error) {
	url := baseURL + "/location-area/" + *location

	//Check cache
	if value, ok := c.cache.Get(url); ok {
		locDetailResp := RespLocationDetail{}
		err := json.Unmarshal(value, &locDetailResp)
		if err != nil {
			return RespLocationDetail{}, err
		}
		return locDetailResp, nil
	}

	//Create request
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationDetail{}, nil
	}

	//Send request
	response, err := c.httpClient.Do(request)
	if err != nil {
		return RespLocationDetail{}, nil
	}
	defer response.Body.Close()

	//Parse response to bytes
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return RespLocationDetail{}, nil
	}

	//Unpack data
	locDetailResp := RespLocationDetail{}
	err = json.Unmarshal(data, &locDetailResp)
	if err != nil {
		return RespLocationDetail{}, err
	}
	c.cache.Add(url, data)

	return locDetailResp, nil
}

func (c *Client) GetPokemon(pokemon *string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + *pokemon

	//Check cache
	if value, ok := c.cache.Get(url); ok {
		pkmn := Pokemon{}
		err := json.Unmarshal(value, &pkmn)
		if err != nil {
			return Pokemon{}, err
		}
		return pkmn, nil
	}

	//Create request
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, nil
	}

	//Send request
	response, err := c.httpClient.Do(request)
	if err != nil {
		return Pokemon{}, nil
	}
	defer response.Body.Close()

	//Parse response to bytes
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return Pokemon{}, nil
	}

	//Unpack data
	pkmn := Pokemon{}
	err = json.Unmarshal(data, &pkmn)
	if err != nil {
		return Pokemon{}, err
	}
	c.cache.Add(url, data)

	return pkmn, nil
}

func (c *Client) GetSpecies(pokemon *string) (PokemonSpecies, error) {
	url := baseURL + "/pokemon-species/" + *pokemon

	//Check cache
	if value, ok := c.cache.Get(url); ok {
		pkmnSpecies := PokemonSpecies{}
		err := json.Unmarshal(value, &pkmnSpecies)
		if err != nil {
			return PokemonSpecies{}, err
		}
		return pkmnSpecies, nil
	}

	//Create request
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonSpecies{}, nil
	}

	//Send request
	response, err := c.httpClient.Do(request)
	if err != nil {
		return PokemonSpecies{}, nil
	}
	defer response.Body.Close()

	//Parse response to bytes
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return PokemonSpecies{}, nil
	}

	//Unpack data
	pkmnSpecies := PokemonSpecies{}
	err = json.Unmarshal(data, &pkmnSpecies)
	if err != nil {
		return PokemonSpecies{}, err
	}
	c.cache.Add(url, data)

	return pkmnSpecies, nil
}
