package tui

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func shouldEditSearchFromList(k string) bool {
	switch k {
	case "ctrl+c", "q", "tab", "shift+tab", "up", "down", "j", "k", "enter", "S", "s", "F", "f", "/":
		return false
	default:
		return true
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		func() tea.Msg { return fetchPokemonList() },
		func() tea.Msg { return fetchSpeciesList() },
		func() tea.Msg { return textinput.Blink() },
		m.sp.Tick,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		leftW, _, _ := m.colWidths()
		searchW := leftW - 16
		if searchW < 10 {
			searchW = 10
		}
		m.searchInput.Width = searchW

	case speciesListLoadedMsg:
		if msg.err == nil {
			m.speciesSet = msg.names
			if m.loaded {
				m.basePokemon = filterSpecies(m.allPokemon, m.speciesSet, m.dataDir)
				m.filteredList = nil
				for _, p := range m.basePokemon {
					if matchListItem(m.searchQuery, p) {
						m.filteredList = append(m.filteredList, p)
					}
				}
				if m.cursor >= len(m.filteredList) {
					m.cursor = len(m.filteredList) - 1
					if m.cursor < 0 {
						m.cursor = 0
					}
				}
				m.listOffset = 0
			}
		}

	case pokemonListLoadedMsg:
		if msg.err != nil {
			m.loaded = true
			m.listErr = msg.err.Error()
		} else {
			m.listErr = ""
			m.allPokemon = msg.pokemon
			m.loaded = true
			if len(m.speciesSet) > 0 {
				m.basePokemon = filterSpecies(msg.pokemon, m.speciesSet, m.dataDir)
			} else {
				m.basePokemon = msg.pokemon
			}
			m.filteredList = nil
			for _, p := range m.basePokemon {
				if matchListItem(m.searchQuery, p) {
					m.filteredList = append(m.filteredList, p)
				}
			}
			if m.cursor >= len(m.filteredList) {
				m.cursor = len(m.filteredList) - 1
				if m.cursor < 0 {
					m.cursor = 0
				}
			}
		}

	case pokemonDetailLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.detailErr = msg.err.Error()
		} else {
			m.detail = msg.detail
			m.currentID = msg.id
			m.pokemonCache[msg.id] = *msg.detail
			m.detailErr = ""
			m.moveOffset = 0
			m.moveCursor = 0
			m.abilityOffset = 0
			m.abilityCursor = 0
			cmds = append(cmds, func() tea.Msg {
				content, err := loadSpriteFromDisk(msg.detail.Name, m.showShiny, m.dataDir)
				return spriteLoadedMsg{content: content, err: err}
			})
		}

	case spriteLoadedMsg:
		if msg.err != nil {
			m.spriteErr = msg.err.Error()
			m.sprite = ""
		} else {
			m.sprite = msg.content
			m.spriteErr = ""
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.sp, cmd = m.sp.Update(msg)
		cmds = append(cmds, cmd)

	case tea.KeyMsg:
		k := msg.String()
		switch k {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "/":
			if m.focus == FocusList || m.focus == FocusMoves || m.focus == FocusAbility {
				m.focus = FocusSearch
				cmds = append(cmds, m.searchInput.Focus())
			}

		case "S", "s":
			if m.focus != FocusSearch && m.detail != nil {
				m.showShiny = !m.showShiny
				cmds = append(cmds, func() tea.Msg {
					content, err := loadSpriteFromDisk(m.detail.Name, m.showShiny, m.dataDir)
					return spriteLoadedMsg{content: content, err: err}
				})
			}

		case "tab", "shift+tab":
			if k == "tab" {
				switch m.focus {
				case FocusSearch:
					m.focus = FocusList
					m.searchInput.Blur()
				case FocusList:
					m.focus = FocusMoves
				case FocusMoves:
					m.focus = FocusAbility
				case FocusAbility:
					m.focus = FocusSearch
					cmds = append(cmds, m.searchInput.Focus())
				}
			} else {
				switch m.focus {
				case FocusSearch:
					m.focus = FocusAbility
					m.searchInput.Blur()
				case FocusList:
					m.focus = FocusSearch
					cmds = append(cmds, m.searchInput.Focus())
				case FocusMoves:
					m.focus = FocusList
				case FocusAbility:
					m.focus = FocusMoves
				}
			}

		case "up":
			if m.focus == FocusList || m.focus == FocusSearch {
				if m.cursor > 0 {
					m.cursor--
				}
				if m.cursor < m.listOffset {
					m.listOffset = m.cursor
				}
			} else if m.focus == FocusMoves && m.detail != nil {
				if m.moveCursor > 0 {
					m.moveCursor--
				}
				if m.moveCursor < m.moveOffset {
					m.moveOffset = m.moveCursor
				}
			} else if m.focus == FocusAbility && m.detail != nil {
				if m.abilityCursor > 0 {
					m.abilityCursor--
				}
				if m.abilityCursor < m.abilityOffset {
					m.abilityOffset = m.abilityCursor
				}
			}

		case "down":
			if m.focus == FocusList || m.focus == FocusSearch {
				if m.cursor < len(m.filteredList)-1 {
					m.cursor++
				}
				listHeight := m.height - 9
				if listHeight < 3 {
					listHeight = 3
				}
				if m.cursor >= m.listOffset+listHeight {
					m.listOffset = m.cursor - listHeight + 1
				}
			} else if m.focus == FocusMoves && m.detail != nil {
				if m.moveCursor < len(m.detail.Moves)-1 {
					m.moveCursor++
				}
				vis := m.colHeight() - 18
				if vis < 2 {
					vis = 2
				}
				if m.moveCursor >= m.moveOffset+vis {
					m.moveOffset = m.moveCursor - vis + 1
				}
			} else if m.focus == FocusAbility && m.detail != nil {
				if m.abilityCursor < len(m.detail.Abilities)-1 {
					m.abilityCursor++
				}
				if m.abilityCursor >= m.abilityOffset+1 {
					m.abilityOffset = m.abilityCursor
				}
			}

		case "k":
			if m.focus == FocusList {
				if m.cursor > 0 {
					m.cursor--
				}
				if m.cursor < m.listOffset {
					m.listOffset = m.cursor
				}
			} else if m.focus == FocusMoves && m.detail != nil {
				if m.moveCursor > 0 {
					m.moveCursor--
				}
				if m.moveCursor < m.moveOffset {
					m.moveOffset = m.moveCursor
				}
			} else if m.focus == FocusAbility && m.detail != nil {
				if m.abilityCursor > 0 {
					m.abilityCursor--
				}
				if m.abilityCursor < m.abilityOffset {
					m.abilityOffset = m.abilityCursor
				}
			}

		case "j":
			if m.focus == FocusList {
				if m.cursor < len(m.filteredList)-1 {
					m.cursor++
				}
				listHeight := m.height - 9
				if listHeight < 3 {
					listHeight = 3
				}
				if m.cursor >= m.listOffset+listHeight {
					m.listOffset = m.cursor - listHeight + 1
				}
			} else if m.focus == FocusMoves && m.detail != nil {
				if m.moveCursor < len(m.detail.Moves)-1 {
					m.moveCursor++
				}
				vis := m.colHeight() - 18
				if vis < 2 {
					vis = 2
				}
				if m.moveCursor >= m.moveOffset+vis {
					m.moveOffset = m.moveCursor - vis + 1
				}
			} else if m.focus == FocusAbility && m.detail != nil {
				if m.abilityCursor < len(m.detail.Abilities)-1 {
					m.abilityCursor++
				}
				if m.abilityCursor >= m.abilityOffset+1 {
					m.abilityOffset = m.abilityCursor
				}
			}

		case "F", "f":
			if m.focus != FocusSearch && m.detail != nil && len(m.availableForms) > 1 {
				m.formIndex = (m.formIndex + 1) % len(m.availableForms)
				nextForm := m.availableForms[m.formIndex]
				if cached, ok := m.pokemonCache[nextForm.ID]; ok {
					m.detail = &cached
					m.currentID = nextForm.ID
					m.detailErr = ""
					m.loading = false
					m.moveOffset = 0
					m.moveCursor = 0
					m.abilityOffset = 0
					m.abilityCursor = 0
					m.sprite = ""
					m.spriteErr = ""
					cmds = append(cmds, func() tea.Msg {
						content, err := loadSpriteFromDisk(nextForm.Name, m.showShiny, m.dataDir)
						return spriteLoadedMsg{content: content, err: err}
					})
				} else {
					m.loading = true
					m.detail = nil
					m.sprite = ""
					m.spriteErr = ""
					m.detailErr = ""
					cmds = append(cmds, fetchPokemonDetail(nextForm.ID))
				}
			}

		case "enter":
			if m.focus == FocusList || m.focus == FocusSearch {
				sel := m.selectedPokemon()
				if sel != nil {
					m.availableForms = findRelatedForms(sel.Name, m.allPokemon, m.dataDir)
					m.formIndex = 0
					if cached, ok := m.pokemonCache[sel.ID]; ok {
						m.detail = &cached
						m.currentID = sel.ID
						m.detailErr = ""
						m.loading = false
						m.moveOffset = 0
						m.moveCursor = 0
						m.abilityOffset = 0
						m.abilityCursor = 0
						cmds = append(cmds, func() tea.Msg {
							content, err := loadSpriteFromDisk(cached.Name, m.showShiny, m.dataDir)
							return spriteLoadedMsg{content: content, err: err}
						})
					} else {
						m.loading = true
						m.detail = nil
						m.sprite = ""
						m.spriteErr = ""
						m.detailErr = ""
						cmds = append(cmds, fetchPokemonDetail(sel.ID))
					}
				}
			}
		}

		if m.focus == FocusSearch || (m.focus == FocusList && shouldEditSearchFromList(k)) {
			var cmd tea.Cmd
			m.searchInput, cmd = m.searchInput.Update(msg)
			cmds = append(cmds, cmd)

			newQuery := m.searchInput.Value()
			if newQuery != m.searchQuery {
				m.searchQuery = newQuery
				m.filteredList = nil
				for _, p := range m.basePokemon {
					if matchListItem(m.searchQuery, p) {
						m.filteredList = append(m.filteredList, p)
					}
				}
				if m.cursor >= len(m.filteredList) {
					m.cursor = len(m.filteredList) - 1
					if m.cursor < 0 {
						m.cursor = 0
					}
				}
				m.listOffset = 0
			}
		}

	default:
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}
