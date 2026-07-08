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

func convertDetail(d *pokeapi.PokemonDetail) *PokemonDetail {
	types := make([]string, len(d.Types))
	for i, t := range d.Types {
		types[i] = t.Type.Name
	}

	type result struct {
		index int
		info  AbilityInfo
	}
	ch := make(chan result, len(d.Abilities))
	for i, a := range d.Abilities {
		go func(idx int, ability pokeapi.AbilitySlot) {
			name := ability.Ability.Name
			desc := ""
			if ability.Ability.URL != "" {
				if ad, err := pokeapi.FetchAbility(ability.Ability.URL); err == nil {
					for _, ee := range ad.EffectEntries {
						if ee.Language.Name == "en" {
							desc = strings.ReplaceAll(ee.ShortEffect, "\n", " ")
							if desc == "" {
								desc = strings.ReplaceAll(ee.Effect, "\n", " ")
							}
							break
						}
					}
					if desc == "" && len(ad.EffectEntries) > 0 {
						desc = strings.ReplaceAll(ad.EffectEntries[0].ShortEffect, "\n", " ")
					}
				}
			}
			ch <- result{idx, AbilityInfo{Name: name, Description: desc}}
		}(i, a)
	}
	abilities := make([]AbilityInfo, len(d.Abilities))
	for range d.Abilities {
		r := <-ch
		abilities[r.index] = r.info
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


