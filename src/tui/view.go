package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if !m.ready {
		return "\n  Loading..."
	}

	frameW, _ := borderInactive.GetFrameSize()
	minWidth := 3*frameW + 4 + 26 + 28 + 32
	if m.width < minWidth {
		return lipgloss.NewStyle().
			Width(m.width).
			Height(m.height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(fmt.Sprintf("Terminal too narrow\nResize to at least %d columns", minWidth))
	}
	if m.height < 18 {
		return lipgloss.NewStyle().
			Width(m.width).
			Height(m.height).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Terminal too short\nResize to at least 18 rows")
	}

	left := m.renderLeftColumn()
	center := m.renderCenterColumn()
	right := m.renderRightColumn()

	gap := lipgloss.NewStyle().Width(2).Render("")
	mainContent := lipgloss.JoinHorizontal(
		lipgloss.Top,
		left,
		gap,
		center,
		gap,
		right,
	)

	leftW, centerW, rightW := m.colWidths()
	contentW := leftW + 2 + centerW + 2 + rightW
	footer := m.renderFooter(contentW)
	out := lipgloss.JoinVertical(lipgloss.Left, mainContent, footer)
	lines := strings.Split(out, "\n")
	if len(lines) > m.height {
		out = strings.Join(lines[:m.height], "\n")
	}
	return out
}

func (m Model) colWidths() (left, center, right int) {
	frameW, _ := borderInactive.GetFrameSize()
	hasSprite := m.sprite != ""
	available := m.width - 4 - 3*frameW

	rightPct := 34
	if hasSprite {
		rightPct = 40
	}

	right = available * rightPct / 100
	if right > available/2 {
		right = available / 2
	}
	if right < 32 {
		right = 32
	}

	left = available * 22 / 100
	if left > 35 {
		left = 35
	}
	if left < 26 {
		left = 26
	}

	center = available - left - right
	if center < 28 {
		center = 28
		left = available - center - right
		if left < 26 {
			left = 26
			right = available - left - center
		}
	}
	return
}

func (m Model) colHeight() int {
	h := m.height - 3
	if h < 10 {
		h = 10
	}
	return h
}

func (m Model) renderLeftColumn() string {
	leftW, _, _ := m.colWidths()
	colH := m.colHeight()

	listH := colH
	if listH < 6 {
		listH = 6
	}

	listStyle := m.listBorder()
	if m.focus == FocusSearch {
		listStyle = borderFocused
	}
	listStyle = listStyle.Width(leftW).Height(listH)

	searchPrefix := labelStyle.Render("Search: ")
	searchInput := m.searchInput
	frameW, _ := listStyle.GetFrameSize()
	innerW := leftW - frameW
	searchInputW := innerW - lipgloss.Width("Search: ") - 1
	if searchInputW < 6 {
		searchInputW = 6
	}
	searchInput.Width = searchInputW
	searchLine := searchPrefix + searchInput.View()
	searchBlockH := lipgloss.Height(searchLine) + 1
	maxItems := listH - 2 - searchBlockH
	if maxItems < 1 {
		maxItems = 1
	}

	var bodyContent string
	if !m.loaded {
		bodyContent = lipgloss.JoinHorizontal(
			lipgloss.Center,
			m.sp.View(),
			" Loading Pok\u00e9mon list...",
		)
	} else if m.listErr != "" {
		bodyContent = errorStyle.Render("Error: " + m.listErr)
	} else if len(m.filteredList) == 0 {
		switch {
		case m.searchQuery != "":
			bodyContent = fmt.Sprintf("  No matches for %q", m.searchQuery)
		case len(m.basePokemon) == 0 && len(m.allPokemon) > 0:
			dir := m.dataDir
			if len(dir) > leftW-6 {
				dir = dir[:leftW-9] + "..."
			}
			bodyContent = lipgloss.NewStyle().Foreground(gray).Render(
				fmt.Sprintf("  No Pok\u00e9mon sprites found in:\n  %s\n\n  Run from the project folder or\n  set POKETUI_DATA", dir),
			)
		default:
			bodyContent = "  No Pok\u00e9mon found"
		}
	} else {
		end := m.listOffset + maxItems
		if end > len(m.filteredList) {
			end = len(m.filteredList)
		}
		var lines []string
		labelW := leftW - 8
		if labelW < 10 {
			labelW = 10
		}
		for i := m.listOffset; i < end; i++ {
			p := m.filteredList[i]
			label := fmt.Sprintf("%3d %s", p.ID, formatName(p.Name))
			if len(label) > labelW {
				label = label[:labelW-3] + "..."
			}
			if i == m.cursor {
				lines = append(lines, selectedItemStyle.Render("▸ "+label))
			} else {
				lines = append(lines, normalItemStyle.Render("  "+label))
			}
		}
		bodyContent = strings.Join(lines, "\n")
	}

	listContent := lipgloss.JoinVertical(lipgloss.Left, searchLine, "", bodyContent)
	return listStyle.Render(listContent)
}

func (m Model) renderCenterColumn() string {
	_, centerW, _ := m.colWidths()
	colH := m.colHeight()

	if m.detail == nil && !m.loading {
		return borderInactive.
			Width(centerW).
			Height(colH).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Select a Pok\u00e9mon\nto view details")
	}

	if m.loading {
		loadingContent := lipgloss.JoinVertical(
			lipgloss.Center,
			"",
			m.sp.View(),
			"Loading Pok\u00e9mon data...",
		)
		return borderInactive.
			Width(centerW).
			Height(colH).
			Align(lipgloss.Center, lipgloss.Center).
			Render(loadingContent)
	}

	if m.detailErr != "" {
		return borderInactive.
			Width(centerW).
			Height(colH).
			Align(lipgloss.Center, lipgloss.Center).
			Render(errorStyle.Render(m.detailErr))
	}

	detail := m.detail
	var sections []string

	sections = append(sections, columnHeader.Render("Stats"))

	statNames := []string{"hp", "attack", "defense", "special-attack", "special-defense", "speed"}
	statLabels := []string{"HP", "Atk", "Def", "SpA", "SpD", "Spe"}
	barMax := centerW - 20
	if barMax < 12 {
		barMax = 12
	}
	if barMax > 60 {
		barMax = 60
	}

	for i, key := range statNames {
		val := detail.Stats[key]
		color := statColor(val)
		filled := int(math.Round(float64(val) / 255.0 * float64(barMax)))
		if filled > barMax {
			filled = barMax
		}
		empty := barMax - filled
		bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
		coloredBar := lipgloss.NewStyle().Foreground(color).Render(bar)
		statLine := fmt.Sprintf(" %-4s %s %3d", statLabels[i], coloredBar, val)
		sections = append(sections, statLine)
		sections = append(sections, "")
	}

	if len(detail.Moves) > 0 && colH > 19 {
		movesLabel := columnHeader.Render("Moves")

		movesH := colH - 16
		if movesH > 30 {
			movesH = 30
		}
		if movesH < 3 {
			movesH = 3
		}

		maxMoves := movesH - 1
		end := m.moveOffset + maxMoves
		if end > len(detail.Moves) {
			end = len(detail.Moves)
		}
		var moveLines []string
		for i := m.moveOffset; i < end; i++ {
			mv := detail.Moves[i]
			moveStr := fmt.Sprintf("Lv%2d %s", mv.Level, formatName(mv.Name))
			if i == m.moveCursor {
				moveLines = append(moveLines, selectedItemStyle.Render("▸ "+moveStr))
			} else {
				moveLines = append(moveLines, "  "+moveStr)
			}
		}
		movesContent := strings.Join(moveLines, "\n")
		if len(detail.Moves) > maxMoves {
			scrollHint := lipgloss.NewStyle().Foreground(gray).Render(
				fmt.Sprintf("(%d moves, ↑/↓ scroll)", len(detail.Moves)),
			)
			movesContent += "\n" + scrollHint
		}
		movesW := centerW - 4
		if movesW < 20 {
			movesW = 20
		}
		sections = append(sections, movesLabel, m.movesBorder().Width(movesW).Render(movesContent))
	}

	allContent := strings.Join(sections, "\n")

	maxInner := colH - 2
	if lines := strings.Split(allContent, "\n"); len(lines) > maxInner {
		lines = lines[:maxInner]
		allContent = strings.Join(lines, "\n")
	}

	return borderInactive.
		Width(centerW).
		Height(colH).
		Align(lipgloss.Left, lipgloss.Center).
		Render(allContent)
}

func (m Model) renderRightColumn() string {
	_, _, rightW := m.colWidths()
	colH := m.colHeight()
	hasDetail := m.detail != nil

	if !hasDetail && m.sprite == "" && m.spriteErr == "" {
		return borderInactive.
			Width(rightW).
			Height(colH).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Select a Pok\u00e9mon\nto view artwork")
	}

	frameW, _ := borderInactive.GetFrameSize()
	innerW := rightW - frameW

	compactSection := ""
	if hasDetail {
		detail := m.detail
		var parts []string

		nameLine := titleStyle.Render(formatName(detail.Name)) +
			"  " + valueStyle.Render(fmt.Sprintf("#%03d", detail.ID))
		parts = append(parts, nameLine)

		if len(m.availableForms) > 1 {
			formInfo := lipgloss.NewStyle().Foreground(yellow).Bold(true).Render(
				fmt.Sprintf("Form %d/%d  ([F] next)", m.formIndex+1, len(m.availableForms)),
			)
			parts = append(parts, formInfo)
		}

		var typeBadges []string
		for _, t := range detail.Types {
			typeBadges = append(typeBadges, renderTypeBadge(t))
		}
		parts = append(parts, strings.Join(typeBadges, " "))

		infoLine := labelStyle.Render("Height:") + " " + valueStyle.Render(fmt.Sprintf("%.1f m", detail.Height)) +
			"  " + labelStyle.Render("Weight:") + " " + valueStyle.Render(fmt.Sprintf("%.1f kg", detail.Weight))
		parts = append(parts, infoLine)

		variant := "Regular"
		if m.showShiny {
			variant = "Shiny"
		}
		parts = append(parts, labelStyle.Render(fmt.Sprintf("Variant: %s (S)", variant)))

		compactSection = strings.Join(parts, "\n")
	}

	abilHeader := columnHeader.Render("Abilities")

	var abilContent string
	abilW := innerW
	if abilW < 24 {
		abilW = 24
	}
	abilInner := abilW - 4
	if hasDetail && len(m.detail.Abilities) > 0 {
		detail := m.detail
		var lines []string
		for _, a := range detail.Abilities {
			nameStr := formatName(a.Name)
			if a.Name == detail.Abilities[m.abilityCursor].Name {
				lines = append(lines, selectedItemStyle.Render("▸ "+nameStr))
				descLines := wordWrap(a.Description, abilInner-2)
				for _, dl := range descLines {
					lines = append(lines, "  "+dl)
				}
			} else {
				lines = append(lines, "  "+nameStr)
			}
		}
		abilContent = strings.Join(lines, "\n")
	}

	innerH := colH - 2
	spriteH := innerH - 11
	if spriteH < 4 {
		spriteH = 4
	}

	var spriteSection string
	if m.spriteErr != "" {
		spriteSection = errorStyle.Render(m.spriteErr)
	} else if m.sprite != "" {
		spriteLines := strings.Split(m.sprite, "\n")
		var displayLines []string
		for _, line := range spriteLines {
			if len(displayLines) >= spriteH {
				break
			}
			trimmed := strings.TrimRight(line, " \t\r")
			if trimmed == "" && len(displayLines) == 0 {
				continue
			}
			displayLines = append(displayLines, line)
		}
		remaining := len(spriteLines) - len(displayLines)
		spriteSection = strings.Join(displayLines, "\n")
		if remaining > 0 {
			spriteSection += "\n" + lipgloss.NewStyle().Foreground(gray).Render(
				fmt.Sprintf("(%d more lines)", remaining),
			)
		}
	} else if hasDetail {
		spriteSection = "Loading sprite..."
	}

	var allContent string
	if hasDetail {
		sep := lipgloss.NewStyle().Foreground(gray).Render(strings.Repeat("─", innerW))
		abilHeaderSection := lipgloss.JoinVertical(lipgloss.Left,
			abilHeader,
			m.abilityBorder().Width(abilW).Render(abilContent),
		)
		allContent = spriteSection + "\n\n" + compactSection + "\n" + sep + "\n" + abilHeaderSection
	} else {
		allContent = spriteSection
	}

	return borderInactive.
		Width(rightW).
		Height(colH).
		Align(lipgloss.Center, lipgloss.Top).
		Render(allContent)
}

func (m Model) renderFooter(contentW int) string {
	footerW := contentW

	var hints []string
	switch m.focus {
	case FocusSearch:
		hints = append(hints, "[Tab] List")
	case FocusList:
		hints = append(hints, "[Tab] Moves  [Enter] Select  [/] Search")
	case FocusMoves:
		hints = append(hints, "[Tab] Search  [↑/↓] Scroll")
	case FocusAbility:
		hints = append(hints, "[Tab] Search  [↑/↓] Scroll")
	}
	if len(m.availableForms) > 1 {
		hints = append(hints, "[F] Form")
	}
	hints = append(hints, "[S] Shiny  [q] Quit")

	footerText := strings.Join(hints, "  |  ")
	return lipgloss.NewStyle().
		Width(footerW).
		Foreground(gray).
		Render(footerText)
}

func wordWrap(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	var lines []string
	for len(text) > width {
		idx := width
		for idx > 0 && text[idx] != ' ' {
			idx--
		}
		if idx == 0 {
			idx = width
		}
		lines = append(lines, strings.TrimSpace(text[:idx]))
		text = strings.TrimSpace(text[idx:])
	}
	if text != "" {
		lines = append(lines, text)
	}
	return lines
}
