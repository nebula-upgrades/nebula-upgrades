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

type changelogMsg struct {
	index int
	cl    backend.Changelog
	err   error
}

type model struct {
	items         []updates.Item
	cursor        int
	top           int
	mode          mode
	width, height int

	cache  map[int]changelogMsg
	scroll int
}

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

func (m model) bodyHeight() int {
	return max(1, m.height-3)
}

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

func (m model) detailLines() []string {
	r, ok := m.cache[m.cursor]
	if !ok {
		return []string{"loading…"}
	}
	if r.err != nil {
		return wrap("Error: "+r.err.Error(), m.width)
	}
	if len(r.cl.Entries) == 0 {
		return []string{"(Changelog was not found)"}
	}

	var out []string
	for _, e := range r.cl.Entries {
		out = append(out, "── "+e.Version+" ──")
		out = append(out, wrap(e.Text, m.width)...)
		out = append(out, "")
	}
	if !r.cl.Complete {
		out = append(out, wrap("⚠ Installed version was not found in changelog", m.width)...)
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
	v.AltScreen = true
	return v
}

func (m model) viewList() string {
	var b strings.Builder
	b.WriteString(truncate(fmt.Sprintf("nbl — %d updates", len(m.items)), m.width))
	b.WriteString("\n\n")

	for row := 0; row < m.bodyHeight(); row++ {
		i := m.top + row
		if i < len(m.items) {
			it := m.items[i]
			line := fmt.Sprintf("%-28s %s → %s  [%s]",
				it.Update.Name, it.Update.OldVersion, it.Update.NewVersion, it.Manager)

			if i == m.cursor {
				b.WriteString("\x1b[7m" + pad(truncate("> "+line, m.width), m.width) + "\x1b[0m")
			} else {
				b.WriteString(truncate("  "+line, m.width))
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(truncate("[↑/↓] move - [enter] open changelog - [q] exit", m.width))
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
	b.WriteString(truncate("[↑/↓] move - [pgup/pgdn] page - [esc] go back - [q] quit", m.width))
	return b.String()
}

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

func pad(s string, width int) string {
	n := len([]rune(s))
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}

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
