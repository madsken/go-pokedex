package pokeapi

import (
	"testing"
)

func TestDecodeLocations(t *testing.T) {
	t.Run("valid JSON", func(t *testing.T) {
		input := `{
			"count": 2,
			"next": "https://pokeapi.co/api/v2/location?offset=2&limit=2",
			"previous": null,
			"results": [
				{"name": "kanto", "url": "https://pokeapi.co/api/v2/location/1/"},
				{"name": "johto", "url": "https://pokeapi.co/api/v2/location/2/"}
			]
		}`

		locations, err := decodeLocations([]byte(input))
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if locations.Count != 2 {
			t.Errorf("expected Count=2, got %d", locations.Count)
		}

		if len(locations.Result) != 2 {
			t.Errorf("expected 2 results, got %d", len(locations.Result))
		}

		if locations.Result[0].Name != "kanto" {
			t.Errorf("expected first location to be 'kanto', got %s", locations.Result[0].Name)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		input := `{ "count": 2, "results": [ { "name": "kanto" } ` // malformed JSON

		_, err := decodeLocations([]byte(input))
		if err == nil {
			t.Fatal("expected error for invalid JSON, got nil")
		}
	})
}
