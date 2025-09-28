package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func GetRequest(url *url.URL) ([]byte, error) {
	res, err := http.Get(url.String())
	if err != nil {
		return nil, fmt.Errorf("error in GET: %v", err)
	}
	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if res.StatusCode > 299 {
		return nil, fmt.Errorf("bad status code: %v", res.StatusCode)
	}
	if err != nil {
		return nil, fmt.Errorf("error in body read: %v", err)
	}

	return body, nil
}

func decodeLocations(body []byte) (RespLocations, error) {
	locations := RespLocations{}
	err := json.Unmarshal(body, &locations)
	if err != nil {
		return RespLocations{}, fmt.Errorf("error unmarshaling body: %v", err)
	}
	return locations, nil
}
