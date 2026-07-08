<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="icons/pokedex.png">
    <img alt="Poke-Tui" src="icons/pokedex.png" width="64" align="left">
  </picture>
  <h1 align="center">Poke-Tui</h1>
</p>

<p align="center">
  A Pokédex built in the terminal — powered by <a href="https://go.dev/ ">GO</a> and the <a href="https://pokeapi.co/">PokéAPI</a>.
</p>

<p align="center">
  <img src="doc/demo.gif" alt="Poke-Tui Demo" width="700">
</p>

## Features

- **Browse 1000+ Pokémon** — fuzzy search by name or ID with real-time filtering
- **Stats & Types** — view base stats (HP, Atk, Def, SpA, SpD, Spe) with color-coded bars and type badges
- **Moves** — list of learned moves sorted by level, scrollable
- **Abilities** — full ability descriptions fetched from the PokéAPI
- **Sprite Art** — ASCII art sprites (regular & shiny variants) displayed directly in the terminal
- **Pokémon Forms** — cycle through regional forms and variations
- **Keyboard Navigation** — full TUI with Tab focus cycling, Vim-style keys, and dedicated shortcuts
- **Caching** — Pokémon data is cached in-memory for fast subsequent lookups

## Keybindings

| Key | Action |
|-----|--------|
| `Tab` | Cycle focus: Search → List → Moves → Abilities |
| `↑ / ↓` or `k / j` | Navigate lists |
| `Enter` | Select Pokémon and show details |
| `/` | Focus search bar |
| `S` | Toggle shiny sprite |
| `F` | Cycle through Pokémon forms |
| `q` / `Ctrl+C` | Quit |

## Installation

### Prerequisites

- [Go](https://go.dev/dl/) 1.25+

### Linux / macOS

**Quick start (local):**
```bash
git clone https://github.com/DylanZM/Poke-Tui.git
cd Poke-Tui
go build -o poketui .
./poketui
```

**Install globally (use from anywhere):**
```bash
git clone https://github.com/DylanZM/Poke-Tui.git
cd Poke-Tui
go install
poketui
```

Or directly without cloning:
```bash
go install github.com/DylanZM/Poke-Tui@latest
poketui
```

> Make sure `~/go/bin` is in your `PATH` to use `poketui` globally.

### Windows

**Quick start (local):**
```powershell
git clone https://github.com/DylanZM/Poke-Tui.git
cd Poke-Tui
go build -o poketui.exe .
.\poketui.exe
```

**Install globally (use from anywhere):**
```powershell
git clone https://github.com/DylanZM/Poke-Tui.git
cd Poke-Tui
go install
poketui.exe
```

Or directly without cloning:
```powershell
go install github.com/DylanZM/Poke-Tui@latest
poketui.exe
```

> Make sure `%USERPROFILE%\go\bin` is in your `PATH` to use `poketui` globally. You can run it as `poketui` or `poketui.exe`.

## Usage

```bash
./poketui
```

The TUI has three columns:
- **Left** — search bar + scrollable Pokémon list
- **Center** — base stats and move list
- **Right** — ASCII sprite, type badges, height/weight, abilities

## Built With

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — Go TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) — Bubble Tea components (spinner, text input)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [PokéAPI](https://pokeapi.co/) — Pokémon data API

## License

[MIT](LICENSE)
