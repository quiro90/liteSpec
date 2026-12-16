// Package ui talks to the person: messages, menus and numbered prompts.
package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
	"github.com/muesli/termenv"
)

const (
	salmon = lipgloss.Color("#FA8072")
	green  = lipgloss.Color("#64C49D")
	amber  = lipgloss.Color("#E5B567")
	gray   = lipgloss.Color("#808080")
)

// Mark is the colored symbol that precedes a status line.
type Mark struct {
	symbol string
	color  lipgloss.Color
}

var (
	Done    = Mark{"✓", green}
	Removed = Mark{"−", salmon}
	Warning = Mark{"!", salmon}
	Nothing = Mark{"○", salmon}
	Update  = Mark{"↑", amber}
)

// Terminal writes messages and asks questions, with arrow-key menus when
// Interactive and numbered prompts otherwise.
type Terminal struct {
	Language
	Interactive bool

	in       io.Reader
	out      io.Writer
	lines    *bufio.Scanner
	renderer *lipgloss.Renderer
	restore  func() error

	// The opening screen collects what is written until the first menu, which
	// shows it under the animated title and then leaves it printed.
	opening bool
	title   string
	intro   strings.Builder
}

// New detects whether the input and output allow arrow-key menus. Call Close
// when done.
func New(in io.Reader, out io.Writer, lang Language, plain bool) *Terminal {
	t := &Terminal{Language: lang, in: in, out: out, lines: bufio.NewScanner(in)}
	inFile, inputIsFile := in.(*os.File)
	outFile, outputIsFile := out.(*os.File)
	if plain || os.Getenv("TERM") == "dumb" || !inputIsFile || !outputIsFile ||
		!term.IsTerminal(inFile.Fd()) || !term.IsTerminal(outFile.Fd()) {
		return t
	}
	restore, err := termenv.EnableVirtualTerminalProcessing(termenv.NewOutput(outFile))
	if err != nil {
		return t
	}
	t.Interactive = true
	t.restore = restore
	t.renderer = lipgloss.NewRenderer(out)
	return t
}

// Open clears the screen and starts the opening screen.
func (t *Terminal) Open(title string) {
	fmt.Fprint(t.out, "\x1b[2J\x1b[H")
	t.opening, t.title = true, title
}

// Close prints what the opening screen still holds and restores the console.
func (t *Terminal) Close() {
	t.endOpening()
	if t.restore != nil {
		_ = t.restore()
	}
}

func (t *Terminal) endOpening() {
	if t.opening {
		t.opening = false
		fmt.Fprint(t.out, t.header("◆")+t.intro.String())
	}
}

func (t *Terminal) header(diamond string) string {
	return "\n" + t.style(salmon).Bold(true).Render(diamond+" "+t.title) + "\n"
}

// Write makes the terminal usable with fmt.Fprint.
func (t *Terminal) Write(data []byte) (int, error) {
	if t.opening {
		return t.intro.Write(data)
	}
	return t.out.Write(data)
}

func (t *Terminal) style(color lipgloss.Color) lipgloss.Style {
	return t.renderer.NewStyle().Foreground(color)
}

// Slogan prints a secondary line in gray, followed by a blank one.
func (t *Terminal) Slogan(message string) {
	fmt.Fprintf(t, "  %s\n\n", t.style(gray).Render(message))
}

// Status prints a message, preceded by its mark on interactive terminals.
func (t *Terminal) Status(mark Mark, message string) {
	if t.Interactive {
		message = t.style(mark.color).Render(mark.symbol) + " " + message
	}
	fmt.Fprintln(t, message)
}

// Ask prints a label and reads one line.
func (t *Terminal) Ask(label string) (string, error) {
	fmt.Fprint(t, label+": ")
	if !t.lines.Scan() {
		if err := t.lines.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(t.lines.Text()), nil
}
