# Cómo funciona Poke-Tui

Poke-Tui es una aplicación **TUI** (Terminal User Interface) construida con Go usando el framework [Bubbletea](https://github.com/charmbracelet/bubbletea). Este documento explica cómo está estructurada y qué conceptos de Go puedes aprender de ella.

---

## 1. Arquitectura: El patrón Model-View-Update (MVU)

Bubbletea sigue el patrón **The Elm Architecture**, que se compone de tres partes:

```
┌──────────┐     ┌──────────┐     ┌──────────┐
│  Model   │────▶│  Update  │────▶│   View   │
│ (estado) │     │ (lógica) │     │ (dibujo) │
└──────────┘     └──────────┘     └──────────┘
      ▲                                │
      └────────────────────────────────┘
           (el usuario ve y actúa)
```

### Model (`model.go`)
Es una **estructura (struct)** que guarda **todo el estado** de la aplicación:
- Dimensiones de la terminal
- En qué panel está el foco (search, list, moves)
- La lista de Pokémon, el detalle seleccionado, los sprites
- El texto de búsqueda, el cursor, los offsets de scroll

```go
type Model struct {
    width, height int      // Tamaño de la terminal
    focus         Focus    // Panel activo
    searchInput   textinput.Model  // Input de búsqueda
    allPokemon    []listItem       // Todos los Pokémon
    filteredList  []listItem       // Pokémon filtrados por búsqueda
    cursor        int             // Ítem seleccionado
    detail        *PokemonDetail  // Pokémon seleccionado (puntero!)
    sprite        string          // ASCII art
    // ... más campos
}
```

### Update (`update.go`)
Es un **método** que recibe mensajes (`tea.Msg`) y devuelve un nuevo modelo más comandos. **Nunca modificas el modelo directamente**, sino que devuelves una copia modificada (inmutabilidad funcional).

```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width = msg.Width   // ← devuelves m modificado
        m.height = msg.Height
    case tea.KeyMsg:
        switch msg.String() {
        case "q":
            return m, tea.Quit
        }
    }
    return m, tea.Batch(cmds...)
}
```

### View (`view.go`)
Es un **método** que **dibuja** la interfaz como un string. Bubbletea toma este string y lo muestra en la terminal. No hay manipulación directa de la pantalla — solo construyes texto.

```go
func (m Model) View() string {
    // Combinas columnas horizontalmente
    mainContent := lipgloss.JoinHorizontal(lipgloss.Top, left, gap, center, gap, right)
    // Combinas con el footer verticalmente
    return lipgloss.JoinVertical(lipgloss.Left, "\n", mainContent, "\n", footer)
}
```

---

## 2. Punto de entrada (`main.go`)

```go
func main() {
    model := tui.New()                    // 1. Crear modelo inicial
    p := tea.NewProgram(
        model,
        tea.WithAltScreen(),              // 2. Pantalla alternativa (no ensucia la terminal)
        tea.WithMouseCellMotion(),        // 3. Soporte de mouse
    )
    if _, err := p.Run(); err != nil {    // 4. Iniciar el bucle de eventos
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}
```

`tea.NewProgram(model)` inicia el **bucle de eventos**: llama a `Init()`, luego repetidamente `Update()` → `View()`.

---

## 3. Layout: cómo se dividen las columnas

Las funciones `colWidths()` y `colHeight()` en `view.go` calculan cuánto espacio le toca a cada columna según el tamaño de la terminal.

### División de ancho

```
┌─── left ───┬─ gap ─┬── center ──┬─ gap ─┬── right ──┐
│   22-35    │  2    │  restante  │  2    │  32-50%   │
│   (22%)    │       │  (min 28)  │       │  (34%)    │
└────────────┴───────┴────────────┴───────┴───────────┘
                         total = m.width
```

```go
func (m Model) colWidths() (left, center, right int) {
    right = m.width * 34 / 100   // 34% del ancho
    left  = m.width * 22 / 100   // 22% del ancho
    center = m.width - left - right - 4  // lo que sobra (4 = gaps)
    // ... clamping con valores mínimos/máximos
}
```

### División de altura

```
┌─────────────────────────┐
│  \n (1 línea)           │
│  ┌─ columnas ─────────┐ │  ← colH = m.height - 3
│  │   (3 columnas)     │ │
│  └────────────────────┘ │
│  \n (1 línea)           │
│  footer (1 línea)       │
└─────────────────────────┘
      total = m.height
```

### Por qué se veía cortado (y cómo lo arreglamos)

1. **Columna izquierda**: El cálculo de `listH` tenía `-2` en vez de `-1`, dejando la columna 1 línea más corta de lo debido. La lista se veía cortada porque el espacio disponible era menor al real.

2. **Columna central**: El cálculo de `movesH` usaba `colH - 15`, lo que hacía que el contenido total excediera la altura disponible. Los movimientos se salían del borde inferior. Lo cambiamos a `colH - 18` para que todo quepa dentro de la columna.

3. **Columna derecha (sprites)**: Las líneas del sprite podían ser más anchas que la columna, desbordando el borde derecho. Agregamos truncamiento de ancho con `maxWidth`.

4. **Check de altura mínima**: Agregamos una verificación `m.height < 18` para evitar terminales demasiado pequeñas.

---

## 4. Estilos con Lipgloss

[Lipgloss](https://github.com/charmbracelet/lipgloss) es el motor de estilos. Funciona como CSS pero en Go:

```go
var borderFocused = lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).   // Borde redondeado
    BorderForeground(purple).           // Color del borde
    Padding(0, 1)                       // Padding interno: 0 vertical, 1 horizontal
```

Los estilos se combinan por composición y se aplican con `.Render()`.

---

## 5. Flujo de datos

```
1. Init()
   ├── fetchPokemonList()   ───▶ PokeAPI ──▶ pokemonListLoadedMsg
   └── fetchSpeciesList()   ───▶ PokeAPI ──▶ speciesListLoadedMsg

2. Usuario escribe en el search ──▶ se filtra filteredList con fuzzyMatch()

3. Usuario presiona Enter ──▶ fetchPokemonDetail(id) ──▶ pokemonDetailLoadedMsg
                                  │
                                  └──▶ loadSpriteFromDisk() ──▶ spriteLoadedMsg

4. Update() procesa el mensaje y actualiza el Model

5. View() renderiza el Model actualizado como string
```

Los **comandos** (`tea.Cmd`) son funciones que se ejecutan asíncronamente y devuelven un mensaje. Es la forma de hacer operaciones sin bloquear la UI:

```go
func fetchPokemonDetail(id int) tea.Cmd {
    return func() tea.Msg {
        detail, err := pokeapi.FetchPokemonDetail(id)
        return pokemonDetailLoadedMsg{id: id, detail: detail, err: err}
    }
}
```

---

## 6. Conceptos de Go que puedes aprender aquí

### Paquetes y exportación
- `package tui` — los archivos en `internal/tui/` comparten el mismo paquete
- `type Model struct` — exportado (empieza con mayúscula), accesible desde `main.go`
- `colWidths()` — **no exportado** (minúscula), solo visible dentro del paquete

### Punteros vs valores
- `m Model` en `View()` — recibe una **copia** del modelo
- `m *Model` en métodos — recibe el modelo por referencia
- `detail *PokemonDetail` en el struct — campo opcional (puede ser `nil`)

### Switch type assertion
```go
switch msg := msg.(type) {
case tea.WindowSizeMsg:  // msg tiene tipo tea.WindowSizeMsg aquí
case tea.KeyMsg:         // msg tiene tipo tea.KeyMsg aquí
}
```

### Slices y rebanado
```go
movesContent := strings.Join(moveLines, "\n")
```
Los slices en Go son vistas dinámicas de arrays. Cuidado al modificar slices mientras los iteras — a veces causan bugs sutiles.

### Defer y recursos
No se usa `defer` aquí, pero en general Go lo usa para liberar recursos (cerrar archivos, conexiones).

### Maps
```go
pokemonCache map[int]PokemonDetail  // caché de Pokémon ya cargados
```
Los maps en Go devuelven el valor cero si la clave no existe (no lanzan error).

### Cierre de variables (closures)
Las funciones anónimas capturan variables del entorno:
```go
cmds = append(cmds, func() tea.Msg {
    content, err := loadSpriteFromDisk(m.detail.Name, m.showShiny)
    return spriteLoadedMsg{content: content, err: err}
})
```

### Errores como valores
Go trata errores como valores que se retornan, no como excepciones:
```go
if msg.err != nil {
    m.listErr = msg.err.Error()
}
```

### Formateo de strings
```go
fmt.Sprintf("Lv%2d %s", mv.Level, formatName(mv.Name))  // "Lv 5 Growl"
fmt.Sprintf("#%03d", detail.ID)                          // "#025"
```

### math.round y conversiones
```go
filled := int(math.Round(float64(val) / 255.0 * float64(barMax)))
```
Go requiere **conversión explícita** entre tipos numéricos.

---

## 7. Librerías usadas

| Librería | Propósito |
|---|---|
| `charmbracelet/bubbletea` | Framework TUI (event loop, modelo MVU) |
| `charmbracelet/bubbles` | Widgets: textinput (búsqueda), spinner (carga) |
| `charmbracelet/lipgloss` | Estilos: bordes, colores, alineación, layout |

---

## 8. Resumen del flujo completo

```
Terminal redimensiona ──▶ tea.WindowSizeMsg ──▶ Update: guarda width/height
                                                        │
Usuario escribe      ──▶ tea.KeyMsg           ──▶ Update: filtra lista
                                                        │
Usuario presiona Enter ──▶ Update: lanza fetchPokemonDetail()
                                                        │
PokeAPI responde     ──▶ pokemonDetailLoadedMsg ──▶ Update: guarda detail
                                                        │
                           Update: lanza loadSpriteFromDisk()
                                                        │
Sprite cargado       ──▶ spriteLoadedMsg ──▶ Update: guarda sprite
                                                        │
View() dibuja todo   ──▶ string ──▶ Terminal muestra UI actualizada
```

---

## Para aprender más

- [Documentación de Bubbletea](https://github.com/charmbracelet/bubbletea)
- [Tour de Go (oficial)](https://go.dev/tour/)
- [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests)
