package ui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type menuState int

const (
	menuOpen menuState = iota
	menuConfirmed
	menuCancelled
)

// menu is an arrow-key list. It always shows every option; only a terminal
// with fewer rows than options makes it scroll, saying how many are hidden.
type menu struct {
	terminal *Terminal
	title    string
	hint     string
	options  []string
	marked   []bool // nil when a single option is chosen
	required string // shown when confirming without any mark

	cursor  int
	offset  int // first visible option
	width   int // 0 until the terminal reports its size
	height  int
	problem string
	frame   int // title animation of the opening screen
	state   menuState
}

func (t *Terminal) newMenu(q Question, hint string) *menu {
	return &menu{terminal: t, title: q.Title, hint: hint, options: q.Options}
}

func (t *Terminal) runMenu(m *menu) error {
	_, err := tea.NewProgram(m, tea.WithInput(t.in), tea.WithOutput(t.out)).Run()
	t.endOpening()
	if err != nil && !errors.Is(err, tea.ErrInterrupted) {
		return err
	}
	if m.state != menuConfirmed {
		return Cancelled(t.Language)
	}
	return nil
}

const titleFrames = 6

type titleTick struct{}

func nextTitleFrame() tea.Cmd {
	return tea.Tick(180*time.Millisecond, func(time.Time) tea.Msg { return titleTick{} })
}

func (m *menu) Init() tea.Cmd {
	if m.terminal.opening {
		return nextTitleFrame()
	}
	return nil
}

func (m *menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case titleTick:
		if m.frame++; m.frame < titleFrames {
			return m, nextTitleFrame()
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		m.press(msg.String())
	}
	m.scroll()
	if m.state != menuOpen {
		return m, tea.Quit
	}
	return m, nil
}

func (m *menu) press(key string) {
	m.problem = ""
	switch key {
	case "up", "k":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j":
		m.cursor = min(m.cursor+1, len(m.options)-1)
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = len(m.options) - 1
	case " ", "x":
		if m.marked != nil {
			m.marked[m.cursor] = !m.marked[m.cursor]
		}
	case "ctrl+a":
		mark := slices.Contains(m.marked, false)
		for i := range m.marked {
			m.marked[i] = mark
		}
	case "enter":
		if m.marked != nil && !slices.Contains(m.marked, true) {
			m.problem = m.required
			return
		}
		m.state = menuConfirmed
	case "esc", "ctrl+c":
		m.state = menuCancelled
	}
}

// layout returns how many options fit and whether there is room for the blank
// lines around them.
func (m *menu) layout() (visible int, spaced bool) {
	count := len(m.options)
	room := m.height - 1 - lipgloss.Height(m.footer()) // without the title
	if m.height == 0 || room >= count+2 {
		return count, true
	}
	if room >= count {
		return count, false
	}
	return max(room-2, 1), false // two rows tell how many options are hidden
}

// scroll moves the visible options just enough to include the cursor.
func (m *menu) scroll() {
	visible, _ := m.layout()
	m.offset = min(m.offset, m.cursor, len(m.options)-visible)
	m.offset = max(m.offset, m.cursor-visible+1)
}

func (m *menu) View() string {
	if m.state != menuOpen {
		return ""
	}
	visible, spaced := m.layout()
	end := m.offset + visible

	lines := []string{m.terminal.renderer.NewStyle().Bold(true).Render(m.title)}
	if spaced {
		lines = append(lines, "")
	}
	if visible < len(m.options) {
		lines = append(lines, m.hidden("↑", m.offset))
	}
	for index := m.offset; index < end; index++ {
		lines = append(lines, m.option(index))
	}
	if visible < len(m.options) {
		lines = append(lines, m.hidden("↓", len(m.options)-end))
	}
	if spaced {
		lines = append(lines, "")
	}
	lines = append(lines, m.footer())

	body := m.terminal.renderer.NewStyle().PaddingLeft(2).Render(strings.Join(lines, "\n"))
	return m.opening() + body
}

// opening is the animated title and everything written before this menu.
func (m *menu) opening() string {
	if !m.terminal.opening {
		return ""
	}
	diamond := "◆"
	if m.frame < titleFrames && m.frame%2 == 1 {
		diamond = " "
	}
	intro := m.terminal.intro.String()
	if m.width > 0 && intro != "" {
		// Width also pads the last line, so its line break goes afterwards.
		intro = m.terminal.renderer.NewStyle().Width(m.width).Render(strings.TrimSuffix(intro, "\n")) + "\n"
	}
	return m.terminal.header(diamond) + intro
}

func (m *menu) option(index int) string {
	accent, plain := m.terminal.style(salmon), m.terminal.renderer.NewStyle()
	pointer, label := "  ", plain
	if index == m.cursor {
		pointer, label = accent.Render("›")+" ", accent.Bold(true)
	}
	if m.marked == nil {
		return pointer + label.Render(m.options[index])
	}
	box := plain.Faint(true).Render("[ ]")
	if m.marked[index] {
		box, label = accent.Render("[✓]"), accent.Bold(index == m.cursor)
	}
	return pointer + box + " " + label.Render(m.options[index])
}

func (m *menu) hidden(arrow string, count int) string {
	if count == 0 {
		return ""
	}
	return m.terminal.style(gray).Render(fmt.Sprintf("  %s %d %s", arrow, count, m.terminal.Text("más", "more")))
}

// footer shows the keys, or what prevents confirming.
func (m *menu) footer() string {
	style, text := m.terminal.style(gray), m.hint
	if m.problem != "" {
		style, text = m.terminal.style(amber), m.problem
	}
	if m.width > 4 {
		style = style.Width(m.width - 3)
	}
	return style.Render(text)
}
