package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"nbl/internal/backend"
	"nbl/internal/updates"
)

type mode int

const (
	modeList mode = iota
	modeDetail
)

// changelogMsg è il messaggio che arriva quando un changelog è stato scaricato.
type changelogMsg struct {
	index int
	cl    backend.Changelog
	err   error
}

type model struct {
	items         []updates.Item
	cursor        int // riga selezionata
	top           int // prima riga visibile della lista
	mode          mode
	width, height int

	cache  map[int]changelogMsg // changelog già scaricati, per indice
	scroll int                  // scorrimento nella vista di dettaglio
}

// Run apre la TUI e ritorna quando l'utente esce.
func Run(items []updates.Item) error {
	m := model{
		items:  items,
		cache:  map[int]changelogMsg{},
		width:  80,
		height: 24,
	}
	_, err := tea.NewProgram(m).Run()
	return err
}

// fetch è un Cmd: scarica il changelog in background e poi manda un messaggio.
func fetch(i int, it updates.Item) tea.Cmd {
	return func() tea.Msg {
		cl, err := it.Backend.Changes(it.Update)
		return changelogMsg{index: i, cl: cl, err: err}
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ensureVisible()
		m.scroll = min(m.scroll, m.maxScroll())

	case changelogMsg:
		m.cache[msg.index] = msg

	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" || key == "q" {
			return m, tea.Quit
		}
		if m.mode == modeDetail {
			return m.detailKey(key), nil
		}
		return m.listKey(key)
	}
	return m, nil
}

func (m model) listKey(key string) (tea.Model, tea.Cmd) {
	h := m.bodyHeight()
	last := len(m.items) - 1

	switch key {
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(last, m.cursor+1)
	case "pgup":
		m.cursor = max(0, m.cursor-h)
	case "pgdown":
		m.cursor = min(last, m.cursor+h)
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = last
	case "enter", "right", "l":
		m.mode = modeDetail
		m.scroll = 0
		if _, ok := m.cache[m.cursor]; !ok {
			return m, fetch(m.cursor, m.items[m.cursor])
		}
	}
	m.ensureVisible()
	return m, nil
}

func (m model) detailKey(key string) model {
	h := m.bodyHeight()

	switch key {
	case "esc", "left", "h", "backspace":
		m.mode = modeList
		return m
	case "up", "k":
		m.scroll--
	case "down", "j":
		m.scroll++
	case "pgup":
		m.scroll -= h
	case "pgdown":
		m.scroll += h
	case "home", "g":
		m.scroll = 0
	case "end", "G":
		m.scroll = m.maxScroll()
	}
	m.scroll = max(0, min(m.scroll, m.maxScroll()))
	return m
}

// bodyHeight è il numero di righe disponibili per il contenuto:
// l'altezza totale meno intestazione, riga vuota e riga di aiuto.
func (m model) bodyHeight() int {
	return max(1, m.height-3)
}

// ensureVisible fa scorrere la lista in modo che la riga selezionata si veda.
func (m *model) ensureVisible() {
	h := m.bodyHeight()
	if m.cursor < m.top {
		m.top = m.cursor
	}
	if m.cursor >= m.top+h {
		m.top = m.cursor - h + 1
	}
}

func (m model) maxScroll() int {
	return max(0, len(m.detailLines())-m.bodyHeight())
}

// detailLines costruisce le righe del changelog dell'elemento selezionato.
func (m model) detailLines() []string {
	r, ok := m.cache[m.cursor]
	if !ok {
		return []string{"Caricamento del changelog…"}
	}
	if r.err != nil {
		return wrap("Errore: "+r.err.Error(), m.width)
	}
	if len(r.cl.Entries) == 0 {
		return []string{"(nessuna voce di changelog disponibile)"}
	}

	var out []string
	for _, e := range r.cl.Entries {
		out = append(out, "── "+e.Version+" ──")
		out = append(out, wrap(e.Text, m.width)...)
		out = append(out, "")
	}
	if !r.cl.Complete {
		out = append(out, wrap("⚠ versione installata non trovata nel changelog: mostro solo l'ultima voce", m.width)...)
	}
	return out
}

func (m model) View() tea.View {
	var s string
	if m.mode == modeList {
		s = m.viewList()
	} else {
		s = m.viewDetail()
	}
	v := tea.NewView(s)
	v.AltScreen = true // schermo intero, il terminale si ripristina all'uscita
	return v
}

func (m model) viewList() string {
	var b strings.Builder
	b.WriteString(truncate(fmt.Sprintf("nbl — %d aggiornamenti", len(m.items)), m.width))
	b.WriteString("\n\n")

	for row := 0; row < m.bodyHeight(); row++ {
		i := m.top + row
		if i < len(m.items) {
			it := m.items[i]
			line := fmt.Sprintf("%-28s %s → %s  [%s]",
				it.Update.Name, it.Update.OldVersion, it.Update.NewVersion, it.Manager)

			if i == m.cursor {
				// \x1b[7m = colori invertiti, \x1b[0m = torna normale
				b.WriteString("\x1b[7m" + pad(truncate("> "+line, m.width), m.width) + "\x1b[0m")
			} else {
				b.WriteString(truncate("  "+line, m.width))
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(truncate("↑/↓ muovi · invio apri changelog · q esci", m.width))
	return b.String()
}

func (m model) viewDetail() string {
	it := m.items[m.cursor]
	lines := m.detailLines()
	h := m.bodyHeight()
	start := min(m.scroll, max(0, len(lines)-h))
	end := min(start+h, len(lines))

	var b strings.Builder
	title := fmt.Sprintf("%s [%s]: %s → %s",
		it.Update.Name, it.Manager, it.Update.OldVersion, it.Update.NewVersion)
	b.WriteString(truncate(title, m.width))
	b.WriteString("\n\n")

	for row := 0; row < h; row++ {
		if start+row < end {
			b.WriteString(lines[start+row])
		}
		b.WriteString("\n")
	}
	b.WriteString(truncate("↑/↓ scorri · pgup/pgdn pagina · esc indietro · q esci", m.width))
	return b.String()
}

// truncate accorcia il testo alla larghezza data, aggiungendo "…".
func truncate(s string, width int) string {
	r := []rune(s)
	if width < 1 {
		return ""
	}
	if len(r) <= width {
		return s
	}
	return string(r[:width-1]) + "…"
}

// pad aggiunge spazi a destra fino alla larghezza data.
func pad(s string, width int) string {
	n := len([]rune(s))
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

// wrap spezza le righe più lunghe della larghezza data.
func wrap(text string, width int) []string {
	width = max(width, 10)
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.ReplaceAll(strings.TrimRight(line, " \t\r"), "\t", "    ")
		r := []rune(line)
		if len(r) == 0 {
			out = append(out, "")
			continue
		}
		for len(r) > width {
			out = append(out, string(r[:width]))
			r = r[width:]
		}
		out = append(out, string(r))
	}
	return out
}
