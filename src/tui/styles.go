package tui

import "github.com/charmbracelet/lipgloss"

var (
	red    = lipgloss.Color("#FF4444")
	yellow = lipgloss.Color("#FFD700")
	green  = lipgloss.Color("#44FF44")
	purple = lipgloss.Color("#AA44FF")
	gray   = lipgloss.Color("#888888")
	white  = lipgloss.Color("#FFFFFF")
	cyan   = lipgloss.Color("#44FFFF")
)

func statColor(val int) lipgloss.Color {
	switch {
	case val < 50:
		return red
	case val < 90:
		return yellow
	default:
		return green
	}
}

var borderInactive = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(gray).
	Padding(0, 1)

var borderFocused = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(purple).
	Padding(0, 1)

var columnHeader = lipgloss.NewStyle().
	Bold(true).
	Foreground(white).
	Underline(true).
	Padding(0, 0)

var labelStyle = lipgloss.NewStyle().
	Foreground(yellow).
	Bold(true)

var valueStyle = lipgloss.NewStyle().
	Foreground(white)

var errorStyle = lipgloss.NewStyle().
	Foreground(red).
	Italic(true)

var selectedItemStyle = lipgloss.NewStyle().
	Foreground(white).
	Background(purple).
	Bold(true)

var normalItemStyle = lipgloss.NewStyle().
	Foreground(white)

var titleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(cyan).
	Padding(0, 0)

var typeBadge = lipgloss.NewStyle().
	Padding(0, 2).
	Bold(true)

func typeColor(t string) lipgloss.Color {
	colors := map[string]string{
		"normal":   "#A8A77A",
		"fire":     "#EE8130",
		"water":    "#6390F0",
		"electric": "#F7D02C",
		"grass":    "#7AC74C",
		"ice":      "#96D9D6",
		"fighting": "#C22E28",
		"poison":   "#A33EA1",
		"ground":   "#E2BF65",
		"flying":   "#A98FF3",
		"psychic":  "#F95587",
		"bug":      "#A6B91A",
		"rock":     "#B6A136",
		"ghost":    "#735797",
		"dragon":   "#6F35FC",
		"dark":     "#705746",
		"steel":    "#B7B7CE",
		"fairy":    "#D685AD",
	}
	if c, ok := colors[t]; ok {
		return lipgloss.Color(c)
	}
	return lipgloss.Color("#AAAAAA")
}

func renderTypeBadge(t string) string {
	c := typeColor(t)
	s := typeBadge.Background(c).Foreground(lipgloss.Color("#FFFFFF"))
	return s.Render(t)
}
