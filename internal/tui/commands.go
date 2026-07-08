package tui

import (
	"sort"
	"strconv"
	"strings"

	"poke-tui/internal/pokeapi"

	tea "github.com/charmbracelet/bubbletea"
)

func extractID(url string) int {
	parts := strings.Split(strings.TrimRight(url, "/"), "/")
	if len(parts) == 0 {
		return 0
	}
	id, _ := strconv.Atoi(parts[len(parts)-1])
	return id
}

func fetchSpeciesList() tea.Msg {
	resp, err := pokeapi.FetchPokemonSpeciesList(2000, 0)
	if err != nil {
		return speciesListLoadedMsg{err: err}
	}
	names := make(map[string]bool, len(resp.Results))
	for _, r := range resp.Results {
		names[strings.ToLower(r.Name)] = true
	}
	return speciesListLoadedMsg{names: names}
}

func fetchPokemonList() tea.Msg {
	resp, err := pokeapi.FetchPokemonList(2000, 0)
	if err != nil {
		return pokemonListLoadedMsg{err: err}
	}
	items := make([]listItem, 0, len(resp.Results))
	for _, r := range resp.Results {
		id := extractID(r.URL)
		if id > 0 {
			items = append(items, listItem{ID: id, Name: r.Name})
		}
	}
	return pokemonListLoadedMsg{pokemon: items}
}

func fetchPokemonDetail(id int) tea.Cmd {
	return func() tea.Msg {
		detail, err := pokeapi.FetchPokemonDetail(id)
		if err != nil {
			return pokemonDetailLoadedMsg{id: id, err: err}
		}
		return pokemonDetailLoadedMsg{id: id, detail: convertDetail(detail)}
	}
}

func fetchAbilityDetail(name string) tea.Cmd {
	return func() tea.Msg {
		desc, err := pokeapi.FetchAbilityDetail(name)
		if err != nil {
			return abilityDetailLoadedMsg{name: name, err: err}
		}
		return abilityDetailLoadedMsg{name: name, description: desc}
	}
}

func convertDetail(d *pokeapi.PokemonDetail) *PokemonDetail {
	types := make([]string, len(d.Types))
	for i, t := range d.Types {
		types[i] = t.Type.Name
	}
	abilities := make([]string, len(d.Abilities))
	for i, a := range d.Abilities {
		abilities[i] = a.Ability.Name
	}
	stats := make(map[string]int, len(d.Stats))
	for _, s := range d.Stats {
		stats[s.Stat.Name] = s.BaseStat
	}
	var moves []MoveEntry
	for _, m := range d.Moves {
		for _, v := range m.VersionGroupDetails {
			if v.LevelLearnedAt > 0 {
				moves = append(moves, MoveEntry{
					Name:  m.Move.Name,
					Level: v.LevelLearnedAt,
				})
				break
			}
		}
	}

	sort.Slice(moves, func(i, j int) bool {
		if moves[i].Level != moves[j].Level {
			return moves[i].Level < moves[j].Level
		}
		return moves[i].Name < moves[j].Name
	})

	return &PokemonDetail{
		ID:        d.ID,
		Name:      d.Name,
		Height:    float64(d.Height) / 10.0,
		Weight:    float64(d.Weight) / 10.0,
		Types:     types,
		Abilities: abilities,
		Stats:     stats,
		Moves:     moves,
	}
}


