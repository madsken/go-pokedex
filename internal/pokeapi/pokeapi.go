package pokeapi

import (
	"fmt"
	"net/url"
)

// https://pokeapi.co/api/v2/location-area/{id or name}/
var currentLocations Locations

func GetMaps() (Locations, error) {
	urlString := "https://pokeapi.co/api/v2/location-area/"
	if currentLocations.Next != "" {
		urlString = currentLocations.Next
	}

	urlParsed, err := url.Parse(urlString)
	if err != nil {
		return Locations{}, fmt.Errorf("url parsing failed: %v", err)
	}

	body, err := GetRequest(urlParsed)
	if err != nil {
		return Locations{}, fmt.Errorf("error in GET requst: %v", err)
	}

	locations, err := decodeLocations(body)
	if err != nil {
		return locations, err
	}
	currentLocations = locations
	return locations, nil
}

func GetMapsb() (Locations, error) {
	urlString := "https://pokeapi.co/api/v2/location-area/"
	if currentLocations.Previous != "" {
		urlString = currentLocations.Previous
	}

	urlParsed, err := url.Parse(urlString)
	if err != nil {
		return Locations{}, fmt.Errorf("url parsing failed: %v", err)
	}

	body, err := GetRequest(urlParsed)
	if err != nil {
		return Locations{}, fmt.Errorf("error in GET requst: %v", err)
	}

	locations, err := decodeLocations(body)
	if err != nil {
		return locations, err
	}
	currentLocations = locations
	return locations, nil
}
