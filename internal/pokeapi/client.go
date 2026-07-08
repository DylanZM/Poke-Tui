package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "https://pokeapi.co/api/v2"

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

func FetchPokemonList(limit, offset int) (*PokemonListResponse, error) {
	url := fmt.Sprintf("%s/pokemon?limit=%d&offset=%d", baseURL, limit, offset)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch list: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch list: status %d", resp.StatusCode)
	}
	var list PokemonListResponse
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode list: %w", err)
	}
	return &list, nil
}

func FetchPokemonSpeciesList(limit, offset int) (*PokemonListResponse, error) {
	url := fmt.Sprintf("%s/pokemon-species?limit=%d&offset=%d", baseURL, limit, offset)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch species: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch species: status %d", resp.StatusCode)
	}
	var list PokemonListResponse
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, fmt.Errorf("decode species: %w", err)
	}
	return &list, nil
}

func FetchPokemonDetail(id int) (*PokemonDetail, error) {
	url := fmt.Sprintf("%s/pokemon/%d", baseURL, id)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch detail %d: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch detail %d: status %d", id, resp.StatusCode)
	}
	var detail PokemonDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, fmt.Errorf("decode detail %d: %w", id, err)
	}
	return &detail, nil
}

func FetchAbilityDetail(name string) (string, error) {
	url := fmt.Sprintf("%s/ability/%s", baseURL, name)
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", fmt.Errorf("fetch ability %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch ability %s: status %d", name, resp.StatusCode)
	}
	var detail AbilityDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return "", fmt.Errorf("decode ability %s: %w", name, err)
	}
	for _, e := range detail.EffectEntries {
		if e.Language.Name == "en" {
			return e.ShortEffect, nil
		}
	}
	return "", nil
}
