package pokeapi

type PokemonListResponse struct {
	Count    int              `json:"count"`
	Next     string           `json:"next"`
	Previous string           `json:"previous"`
	Results  []PokemonSpecies `json:"results"`
}

type PokemonSpecies struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type PokemonDetail struct {
	ID        int           `json:"id"`
	Name      string        `json:"name"`
	Height    int           `json:"height"`
	Weight    int           `json:"weight"`
	Types     []TypeSlot    `json:"types"`
	Abilities []AbilitySlot `json:"abilities"`
	Stats     []Stat        `json:"stats"`
	Moves     []MoveSlot    `json:"moves"`
}

type TypeSlot struct {
	Slot int      `json:"slot"`
	Type TypeInfo `json:"type"`
}

type TypeInfo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type AbilitySlot struct {
	Ability  AbilityInfo `json:"ability"`
	IsHidden bool        `json:"is_hidden"`
}

type AbilityInfo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Stat struct {
	BaseStat int      `json:"base_stat"`
	Stat     StatInfo `json:"stat"`
}

type StatInfo struct {
	Name string `json:"name"`
}

type AbilityDetail struct {
	Name          string        `json:"name"`
	EffectEntries []EffectEntry `json:"effect_entries"`
}

type EffectEntry struct {
	Effect      string       `json:"effect"`
	ShortEffect string       `json:"short_effect"`
	Language    LanguageInfo `json:"language"`
}

type LanguageInfo struct {
	Name string `json:"name"`
}

type MoveSlot struct {
	Move                MoveInfo             `json:"move"`
	VersionGroupDetails []VersionGroupDetail `json:"version_group_details"`
}

type MoveInfo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type VersionGroupDetail struct {
	LevelLearnedAt int `json:"level_learned_at"`
}
