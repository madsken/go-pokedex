package pokeapi

import (
	"fmt"
	"net/url"

	"github.com/madsken/go-pokedex/internal/pokecache"
)

// https://pokeapi.co/api/v2/location-area/{id or name}/
var currentLocations Locations

func checkCache(cache *pokecache.Cache, urlString string) (Locations, bool) {
	bytes, found := cache.Get(urlString)
	if !found {
		return Locations{}, false
	}
	locations, err := decodeLocations(bytes)
	if err != nil {
		return locations, false
	}
	return locations, true
}

func GetMaps(cache *pokecache.Cache) (Locations, error) {
	urlString := "https://pokeapi.co/api/v2/location-area/"
	if currentLocations.Next != "" {
		urlString = currentLocations.Next
	}

	if locations, found := checkCache(cache, urlString); found {
		return locations, nil
	}

	urlParsed, err := url.Parse(urlString)
	if err != nil {
		return Locations{}, fmt.Errorf("url parsing failed: %v", err)
	}

	body, err := GetRequest(urlParsed)
	if err != nil {
		return Locations{}, fmt.Errorf("error in GET requst: %v", err)
	}
	cache.Add(urlString, body)

	locations, err := decodeLocations(body)
	if err != nil {
		return locations, err
	}
	currentLocations = locations
	return locations, nil
}

func GetMapsb(cache *pokecache.Cache) (Locations, error) {
	urlString := "https://pokeapi.co/api/v2/location-area/"
	if currentLocations.Previous != "" {
		urlString = currentLocations.Previous
	}

	if locations, found := checkCache(cache, urlString); found {
		return locations, nil
	}

	urlParsed, err := url.Parse(urlString)
	if err != nil {
		return Locations{}, fmt.Errorf("url parsing failed: %v", err)
	}

	body, err := GetRequest(urlParsed)
	if err != nil {
		return Locations{}, fmt.Errorf("error in GET requst: %v", err)
	}
	cache.Add(urlString, body)

	locations, err := decodeLocations(body)
	if err != nil {
		return locations, err
	}
	currentLocations = locations
	return locations, nil
}
