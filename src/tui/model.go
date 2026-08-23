package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

func spriteExistsOnDisk(name string, dataDir string) bool {
	paths := []string{
		filepath.Join(dataDir, "colorscripts", "small", "regular", name),
		filepath.Join(dataDir, "colorscripts", "large", "regular", name),
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func hasColorscripts(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "colorscripts"))
	return err == nil && fi.IsDir()
}

func resolveDataDir() string {
	if d := os.Getenv("POKETUI_DATA"); d != "" && hasColorscripts(d) {
		return d
	}
	var candidates []string
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Dir(exe))
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			candidates = append(candidates, filepath.Dir(resolved))
		}
	}
	candidates = append(candidates, "/usr/share/poketui")
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		candidates = append(candidates, filepath.Join(xdg, "poketui"))
	} else if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".local", "share", "poketui"))
	}
	for _, c := range candidates {
		if hasColorscripts(c) {
			return c
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

type Focus int

const (
	FocusSearch Focus = iota
	FocusList
	FocusMoves
	FocusAbility
)

type listItem struct {
	ID   int
	Name string
}

type pokemonListLoadedMsg struct {
	pokemon []listItem
	err     error
}

type speciesListLoadedMsg struct {
	names map[string]bool
	err   error
}

type pokemonDetailLoadedMsg struct {
	id     int
	detail *PokemonDetail
	err    error
}

type spriteLoadedMsg struct {
	content string
	err     error
}

type AbilityInfo struct {
	Name        string
	Description string
}

type PokemonDetail struct {
	ID        int
	Name      string
	Height    float64
	Weight    float64
	Types     []string
	Abilities []AbilityInfo
	Stats     map[string]int
	Moves     []MoveEntry
}

type MoveEntry struct {
	Name  string
	Level int
}

type Model struct {
	width, height int
	focus         Focus
	ready         bool
	dataDir       string

	searchInput textinput.Model
	searchQuery string

	allPokemon   []listItem
	basePokemon  []listItem
	filteredList []listItem
	cursor       int
	listOffset   int
	loaded       bool
	listErr      string

	speciesSet     map[string]bool
	pokemonCache   map[int]PokemonDetail
	currentID      int
	detail         *PokemonDetail
	loading        bool
	detailErr      string
	availableForms []listItem
	formIndex      int

	moveOffset int
	moveCursor int

	abilityOffset int
	abilityCursor int

	showShiny bool
	sprite    string
	spriteErr string

	sp spinner.Model
}

func New() Model {
	ti := textinput.New()
	ti.Placeholder = "Search Pok\u00e9mon..."
	ti.CharLimit = 50
	ti.Width = 30
	ti.Prompt = "> "
	ti.Focus()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("63"))

	dataDir := resolveDataDir()

	return Model{
		searchInput:    ti,
		sp:             s,
		allPokemon:     []listItem{},
		filteredList:   []listItem{},
		speciesSet:     make(map[string]bool),
		pokemonCache:   make(map[int]PokemonDetail),
		focus:          FocusSearch,
		showShiny:      false,
		availableForms: []listItem{},
		dataDir:        dataDir,
	}
}

func fuzzyMatch(query, str string) bool {
	query = strings.ToLower(query)
	str = strings.ToLower(str)
	if query == "" {
		return true
	}
	qi := 0
	for si := 0; si < len(str) && qi < len(query); si++ {
		if query[qi] == str[si] {
			qi++
		}
	}
	return qi == len(query)
}

func matchListItem(query string, item listItem) bool {
	if fuzzyMatch(query, item.Name) {
		return true
	}
	if query == "" {
		return false
	}
	idStr := fmt.Sprintf("%d", item.ID)
	return strings.Contains(strings.ToLower(idStr), strings.ToLower(query))
}

func formatName(s string) string {
	if s == "" {
		return ""
	}
	parts := strings.Split(s, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func loadSpriteFromDisk(name string, shiny bool, dataDir string) (string, error) {
	variants := []string{"regular"}
	if shiny {
		variants = []string{"shiny", "regular"}
	}
	for _, variant := range variants {
		paths := []string{
			filepath.Join(dataDir, "colorscripts", "small", variant, name),
			filepath.Join(dataDir, "colorscripts", "large", variant, name),
		}
		for _, p := range paths {
			data, err := os.ReadFile(p)
			if err == nil {
				content := string(data)
				content = strings.TrimSuffix(content, "\n")
				content = strings.TrimRight(content, " ")
				return content, nil
			}
		}
	}
	return "", fmt.Errorf("sprite not found for %s", name)
}

func (m *Model) activeBorder() lipgloss.Style {
	if m.focus == FocusSearch {
		return borderFocused
	}
	return borderInactive
}

func (m *Model) listBorder() lipgloss.Style {
	if m.focus == FocusList {
		return borderFocused
	}
	return borderInactive
}

func (m *Model) movesBorder() lipgloss.Style {
	if m.focus == FocusMoves {
		return borderFocused
	}
	return borderInactive
}

func (m *Model) abilityBorder() lipgloss.Style {
	if m.focus == FocusAbility {
		return borderFocused
	}
	return borderInactive
}

func filterSpecies(all []listItem, species map[string]bool, dataDir string) []listItem {
	var out []listItem
	for _, p := range all {
		if species[p.Name] && spriteExistsOnDisk(p.Name, dataDir) {
			out = append(out, p)
		}
	}
	return out
}

func findRelatedForms(baseName string, all []listItem, dataDir string) []listItem {
	var forms []listItem
	seen := make(map[int]bool)
	for _, p := range all {
		if seen[p.ID] {
			continue
		}
		if p.Name == baseName {
			if spriteExistsOnDisk(p.Name, dataDir) {
				forms = append(forms, p)
			}
			seen[p.ID] = true
		} else if strings.HasPrefix(p.Name, baseName+"-") {
			if spriteExistsOnDisk(p.Name, dataDir) {
				forms = append(forms, p)
			}
			seen[p.ID] = true
		}
	}
	return forms
}

func (m *Model) selectedPokemon() *listItem {
	if len(m.filteredList) == 0 {
		return nil
	}
	if m.cursor < 0 || m.cursor >= len(m.filteredList) {
		return nil
	}
	return &m.filteredList[m.cursor]
}
