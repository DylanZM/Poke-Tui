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

	if m.width < 90 {
		return lipgloss.NewStyle().
			Width(m.width).
			Height(m.height).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Terminal too narrow\nResize to at least 90 columns")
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

	footer := m.renderFooter()
	view := lipgloss.JoinVertical(lipgloss.Left, mainContent, "\n", footer)
	return lipgloss.NewStyle().PaddingTop(2).Render(view)
}

func (m Model) colWidths() (left, center, right int) {
	right = m.width * 34 / 100
	if right < 32 {
		right = 32
	}
	if right > m.width/2 {
		right = m.width / 2
	}

	left = m.width * 22 / 100
	if left < 26 {
		left = 26
	}
	if left > 35 {
		left = 35
	}

	center = m.width - left - right - 4
	if center < 28 {
		center = 28
		left = m.width - center - right - 4
		if left < 26 {
			left = 26
			right = m.width - left - center - 4
		}
	}
	return
}

func (m Model) colHeight() int {
	h := m.height - 5
	if h < 10 {
		h = 10
	}
	return h
}

func (m Model) renderLeftColumn() string {
	leftW, _, _ := m.colWidths()
	colH := m.colHeight()

	searchStyle := borderInactive
	if m.focus == FocusSearch {
		searchStyle = borderFocused
	}
	searchView := searchStyle.Width(leftW).Render(m.searchInput.View())

	listH := colH - lipgloss.Height(searchView) - 2
	if listH < 4 {
		listH = 4
	}

	listStyle := m.listBorder().Width(leftW).Height(listH)

	var listContent string
	if !m.loaded {
		listContent = "  Loading Pok\u00e9mon list..."
	} else if m.listErr != "" {
		listContent = errorStyle.Render("Error: " + m.listErr)
	} else if len(m.filteredList) == 0 {
		listContent = "  No Pok\u00e9mon found"
	} else {
		maxItems := listH - 2
		if maxItems < 3 {
			maxItems = 3
		}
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
		listContent = strings.Join(lines, "\n")
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		searchView,
		"\n",
		listStyle.Render(listContent),
	)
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

	nameLine := titleStyle.Render(formatName(detail.Name)) +
		"  " + valueStyle.Render(fmt.Sprintf("#%03d", detail.ID))
	sections = append(sections, nameLine)

	if len(m.availableForms) > 1 {
		formInfo := lipgloss.NewStyle().Foreground(gray).Italic(true).Render(
			fmt.Sprintf("Form %d/%d  ([F] next)", m.formIndex+1, len(m.availableForms)),
		)
		sections = append(sections, formInfo)
	}

	var typeBadges []string
	for _, t := range detail.Types {
		typeBadges = append(typeBadges, renderTypeBadge(t))
	}
	sections = append(sections, strings.Join(typeBadges, " "))

	infoLine := labelStyle.Render("Height:") + " " + valueStyle.Render(fmt.Sprintf("%.1f m", detail.Height)) +
		"  " + labelStyle.Render("Weight:") + " " + valueStyle.Render(fmt.Sprintf("%.1f kg", detail.Weight))
	sections = append(sections, infoLine)

	abilDescW := centerW - 8
	if abilDescW < 20 {
		abilDescW = 20
	}
	var abilityLines []string
	for _, a := range detail.Abilities {
		abilName := formatName(a)
		if desc, ok := m.abilityCache[a]; ok && desc != "" {
			wrapped := wordWrap(desc, abilDescW)
			abilityLines = append(abilityLines, "  "+abilName)
			for _, line := range strings.Split(wrapped, "\n") {
				abilityLines = append(abilityLines, "    "+line)
			}
		} else {
			abilityLines = append(abilityLines, "  "+abilName)
		}
	}
	sections = append(sections, labelStyle.Render("Abilities:"), strings.Join(abilityLines, "\n"))

	sections = append(sections, "")

	statNames := []string{"hp", "attack", "defense", "special-attack", "special-defense", "speed"}
	statLabels := []string{"HP", "Atk", "Def", "SpA", "SpD", "Spe"}
	barMax := centerW - 24
	if barMax < 8 {
		barMax = 8
	}
	if barMax > 35 {
		barMax = 35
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
		statLine := fmt.Sprintf("%-4s %s %3d", statLabels[i], coloredBar, val)
		sections = append(sections, statLine)
	}

	sections = append(sections, "")

	if len(detail.Moves) > 0 {
		movesLabel := columnHeader.Render("Moves")

		movesH := colH - 15
		if movesH < 4 {
			movesH = 4
		}
		if movesH > 18 {
			movesH = 18
		}

		maxMoves := movesH - 1
		if maxMoves < 1 {
			maxMoves = 1
		}
		end := m.moveOffset + maxMoves
		if end > len(detail.Moves) {
			end = len(detail.Moves)
		}
		var moveLines []string
		for i := m.moveOffset; i < end; i++ {
			mv := detail.Moves[i]
			moveStr := fmt.Sprintf("Lv%2d %s", mv.Level, formatName(mv.Name))
			moveLines = append(moveLines, moveStr)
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

	return borderInactive.
		Width(centerW).
		Height(colH).
		Align(lipgloss.Left, lipgloss.Top).
		Render(allContent)
}

func (m Model) renderRightColumn() string {
	_, _, rightW := m.colWidths()
	colH := m.colHeight()

	var content string
	hasDetail := m.detail != nil
	boxH := colH
	if hasDetail {
		boxH = colH - 1
	}
	if boxH < 6 {
		boxH = 6
	}

	if m.spriteErr != "" {
		content = borderInactive.
			Width(rightW).
			Height(boxH).
			Align(lipgloss.Center, lipgloss.Center).
			Render(errorStyle.Render(m.spriteErr))
	} else if m.sprite != "" {
		spriteLines := strings.Split(m.sprite, "\n")
		maxLines := boxH - 2
		if maxLines < 4 {
			maxLines = 4
		}

		remaining := len(spriteLines)

		contentLines := maxLines
		if remaining > maxLines {
			// reserve 1 line for the hint
			contentLines = maxLines - 1
		}
		if contentLines < 1 {
			contentLines = 1
		}

		var displayLines []string
		for _, line := range spriteLines {
			if len(displayLines) >= contentLines {
				break
			}
			trimmed := strings.TrimRight(line, " \t\r")
			if trimmed == "" && len(displayLines) == 0 {
				continue
			}
			displayLines = append(displayLines, line)
		}

		remaining = len(spriteLines) - len(displayLines)
		if remaining > 0 {
			displayLines = append(displayLines,
				lipgloss.NewStyle().Foreground(gray).Render(
					fmt.Sprintf("(%d more lines)", remaining),
				),
			)
		}

		spriteContent := strings.Join(displayLines, "\n")
		content = borderInactive.
			Width(rightW).
			Height(boxH).
			Align(lipgloss.Center, lipgloss.Top).
			Render(spriteContent)
	} else if hasDetail {
		content = borderInactive.
			Width(rightW).
			Height(boxH).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Loading sprite...")
	} else {
		content = borderInactive.
			Width(rightW).
			Height(boxH).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Select a Pok\u00e9mon\nto view artwork")
	}

	var variantLine string
	if hasDetail {
		variant := "Regular"
		if m.showShiny {
			variant = "Shiny"
		}
		variantLine = labelStyle.Render(fmt.Sprintf("Variant: %s (S)", variant))
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		content,
		variantLine,
	)
}

func (m Model) renderFooter() string {
	footerW := m.width

	var hints []string
	switch m.focus {
	case FocusSearch:
		hints = append(hints, "[Tab] List")
	case FocusList:
		hints = append(hints, "[Tab] Moves  [Enter] Select")
	case FocusMoves:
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

func wordWrap(s string, width int) string {
	if width <= 0 {
		return s
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return ""
	}
	var lines []string
	current := words[0]
	for _, w := range words[1:] {
		if len(current)+1+len(w) <= width {
			current += " " + w
		} else {
			lines = append(lines, current)
			current = w
		}
	}
	lines = append(lines, current)
	return strings.Join(lines, "\n")
}
