package ui

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// screen records the output and closes shown once the menu keys are visible.
type screen struct {
	bytes.Buffer
	shown chan struct{}
}

func (s *screen) Write(data []byte) (int, error) {
	n, err := s.Buffer.Write(data)
	if s.shown != nil && strings.Contains(s.String(), "[Enter]") {
		close(s.shown)
		s.shown = nil
	}
	return n, err
}

// interactive returns a terminal that receives keys once a menu is shown.
func interactive(t *testing.T, lang Language, keys string) (*Terminal, *screen) {
	t.Helper()
	input, keyboard := io.Pipe()
	t.Cleanup(func() { input.Close() })
	shown := make(chan struct{})
	out := &screen{shown: shown}
	go func() {
		defer keyboard.Close()
		select {
		case <-shown:
		case <-time.After(3 * time.Second):
		}
		_, _ = io.WriteString(keyboard, keys)
	}()
	return &Terminal{
		Language: lang, Interactive: true, in: input, out: out,
		renderer: lipgloss.NewRenderer(out, termenv.WithProfile(termenv.TrueColor)),
	}, out
}

func TestChooseUsesTheHighlightedOption(t *testing.T) {
	for _, opening := range []bool{false, true} {
		t.Run(fmt.Sprintf("opening %v", opening), func(t *testing.T) {
			terminal, out := interactive(t, English, "\x1b[B\r")
			if opening {
				terminal.Open("LITESPEC  v1.2.3")
				fmt.Fprintln(terminal, "written before the menu")
			}
			selected, err := terminal.Choose(Question{Title: "Idioma / Language", Options: []string{"Español", "English"}})
			if err != nil || selected != 1 {
				t.Fatalf("down and Enter selected %d, expected English: %v\n%s", selected, err, out.String())
			}
			if opening && !strings.HasSuffix(out.String(), "written before the menu\n") {
				t.Fatalf("the opening screen should stay printed after the menu:\n%q", out.String())
			}
		})
	}
}

func TestChooseManyUsesSpaceInBothLanguages(t *testing.T) {
	for _, test := range []struct {
		lang       Language
		hint, warn string
	}{
		{Spanish, "[Espacio] Marcar", "Marcá al menos una"},
		{English, "[Space] Mark", "Mark at least one"},
	} {
		t.Run(string(test.lang), func(t *testing.T) {
			terminal, out := interactive(t, test.lang, " \x1b[B\x1b[B \r")
			selected, err := terminal.ChooseMany(Question{Options: []string{"Codex", "Claude Code", "Zed"}}, nil)
			if err != nil || !slices.Equal(selected, []int{0, 2}) || !strings.Contains(out.String(), test.hint) {
				t.Fatalf("selected %v, expected Codex and Zed: %v\n%s", selected, err, out.String())
			}

			m := testMenu(terminal, 3, 0, make([]bool, 3))
			m.required = terminal.Text("Marcá al menos una", "Mark at least one")
			m.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if m.state != menuOpen || !strings.Contains(m.View(), test.warn) {
				t.Fatalf("Enter without marks should ask for one:\n%s", m.View())
			}
		})
	}
}

func TestChooseManyKeepsTheMarkedOptions(t *testing.T) {
	terminal, out := interactive(t, Spanish, "\r")
	selected, err := terminal.ChooseMany(Question{Options: []string{"Codex", "Claude Code", "Zed"}}, []int{1})
	if err != nil || !slices.Equal(selected, []int{1}) || !strings.Contains(out.String(), "[✓]") {
		t.Fatalf("Enter should keep the marked option, got %v: %v\n%s", selected, err, out.String())
	}
}

func TestOpeningScreenKeepsTheMenuTitle(t *testing.T) {
	terminal, _ := interactive(t, English, "")
	terminal.Open("LITESPEC  v1.2.3")
	fmt.Fprintln(terminal, "written before the menu")
	lines := strings.Split(testMenu(terminal, 3, 24, nil).View(), "\n")
	if !slices.ContainsFunc(lines, func(line string) bool {
		return strings.Contains(line, "Title") && lipgloss.Width(line) <= 80
	}) {
		t.Fatalf("the title should be on a line of its own:\n%s", strings.Join(lines, "\n"))
	}
}

func TestEscapeCancels(t *testing.T) {
	terminal, _ := interactive(t, Spanish, "\x1b")
	if _, err := terminal.Choose(Question{Options: []string{"one"}}); !errors.Is(err, Cancelled(Spanish)) {
		t.Fatalf("expected a cancellation, got %v", err)
	}
}

func testMenu(terminal *Terminal, count, height int, marked []bool) *menu {
	options := make([]string, count)
	for i := range options {
		options[i] = fmt.Sprintf("<option %d>", i+1)
	}
	m := terminal.newMenu(Question{Title: "Title", Options: options}, "keys")
	m.marked = marked
	m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
	return m
}

// The menu used to hide the options above the cursor, and to start scrolled
// when the last agents were installed.
func TestMenuAlwaysShowsEveryOption(t *testing.T) {
	const count = 15
	terminal, _ := interactive(t, English, "")
	for _, height := range []int{0, 17, 18, 24, 60} {
		for _, marked := range [][]bool{nil, append(make([]bool, count-1), true)} {
			m := testMenu(terminal, count, height, marked)
			for _, key := range []tea.KeyType{tea.KeyDown, tea.KeyUp} {
				for range count + 1 {
					view := m.View()
					for _, option := range m.options {
						if !strings.Contains(view, option) {
							t.Fatalf("height %d, cursor %d: %s is hidden:\n%s", height, m.cursor, option, view)
						}
					}
					if height > 0 && lipgloss.Height(view) > height {
						t.Fatalf("the menu needs %d rows of %d", lipgloss.Height(view), height)
					}
					m.Update(tea.KeyMsg{Type: key})
				}
			}
		}
	}
}

func TestShortTerminalScrollsAndTellsWhatIsHidden(t *testing.T) {
	terminal, _ := interactive(t, English, "")
	m := testMenu(terminal, 15, 10, nil)
	if view := m.View(); !strings.Contains(view, "<option 1>") || !strings.Contains(view, "↓ 9 more") {
		t.Fatalf("expected the first options and a count of the hidden ones:\n%s", view)
	}
	for _, key := range []tea.KeyType{tea.KeyDown, tea.KeyUp} {
		for range 15 {
			view := m.View()
			if !strings.Contains(view, m.options[m.cursor]) || lipgloss.Height(view) > 10 {
				t.Fatalf("the cursor at %d should be visible in 10 rows:\n%s", m.cursor, view)
			}
			m.Update(tea.KeyMsg{Type: key})
		}
	}
	// Enlarging the window shows everything again.
	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	if view := m.View(); !strings.Contains(view, "<option 1>") || !strings.Contains(view, "<option 15>") {
		t.Fatalf("a taller window should show every option:\n%s", view)
	}
}
