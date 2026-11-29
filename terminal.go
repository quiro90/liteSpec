package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
	"github.com/muesli/termenv"
)

type language string

const (
	spanish language = "es"
	english language = "en"
)

func (lang language) text(es, en string) string {
	if lang == english {
		return en
	}
	return es
}

type installationCancelled language

func (cancelled installationCancelled) Error() string {
	return language(cancelled).text("instalación cancelada", "installation cancelled")
}

type terminal struct {
	language
	in          io.Reader
	out         io.Writer
	scanner     *bufio.Scanner
	interactive bool
	height      int
	renderer    *lipgloss.Renderer
	opening     bool
	intro       string
}

func newTerminal(input io.Reader, output io.Writer, lang language, plain bool) (terminal, func()) {
	menu := terminal{language: lang, in: input, out: output, scanner: bufio.NewScanner(input)}
	inFile, inputIsFile := input.(*os.File)
	outFile, outputIsFile := output.(*os.File)
	if plain || os.Getenv("TERM") == "dumb" || !inputIsFile || !outputIsFile ||
		!term.IsTerminal(inFile.Fd()) || !term.IsTerminal(outFile.Fd()) {
		return menu, func() {}
	}
	restore, err := termenv.EnableVirtualTerminalProcessing(termenv.NewOutput(outFile))
	if err != nil {
		return menu, func() {}
	}
	_, menu.height, _ = term.GetSize(outFile.Fd())
	menu.interactive = true
	menu.renderer = lipgloss.NewRenderer(output)
	return menu, func() { _ = restore() }
}

func (menu terminal) accent() lipgloss.Style {
	return menu.renderer.NewStyle().Foreground(lipgloss.Color("#FA8072"))
}

func (menu terminal) slogan() {
	style := menu.renderer.NewStyle().Foreground(lipgloss.Color("#808080"))
	fmt.Fprintln(menu.out, "  "+style.Render(menu.text(
		"Especificaciones breves, gran flexibilidad.",
		"Short specs, plenty of flexibility.",
	)))
	fmt.Fprintln(menu.out)
}

func (menu terminal) status(symbol, color, message string) {
	if menu.interactive {
		symbol = menu.renderer.NewStyle().Foreground(lipgloss.Color(color)).Render(symbol)
		message = symbol + " " + message
	}
	fmt.Fprintln(menu.out, message)
}

func (menu terminal) form(field huh.Field) error {
	theme := huh.ThemeBase()
	theme.Focused.Base = menu.renderer.NewStyle().PaddingLeft(2)
	theme.Focused.Title = menu.renderer.NewStyle().Bold(true)
	theme.Focused.Description = menu.renderer.NewStyle().Foreground(lipgloss.Color("#808080"))
	theme.Focused.SelectSelector = menu.accent().SetString("› ")
	theme.Focused.MultiSelectSelector = theme.Focused.SelectSelector
	theme.Focused.SelectedPrefix = menu.accent().SetString("[✓] ")
	theme.Focused.UnselectedPrefix = menu.renderer.NewStyle().Faint(true).SetString("[ ] ")
	theme.Focused.SelectedOption = menu.accent().Bold(true)
	theme.Focused.TextInput.Prompt = menu.accent()
	theme.Blurred = theme.Focused
	keys := huh.NewDefaultKeyMap()
	keys.Quit.SetKeys("esc", "ctrl+c")
	form := huh.NewForm(huh.NewGroup(field)).WithTheme(theme).WithKeyMap(keys).
		WithInput(menu.in).WithOutput(menu.out).WithAccessible(false).WithShowHelp(false)
	var err error
	if menu.opening {
		screen := &openingForm{form: form, title: menu.accent().Bold(true), intro: menu.intro}
		form.SubmitCmd, form.CancelCmd = tea.Quit, tea.Quit
		_, err = tea.NewProgram(screen, tea.WithInput(menu.in), tea.WithOutput(menu.out)).Run()
		fmt.Fprint(menu.out, screen.header("◆"))
	} else {
		err = form.Run()
	}
	if form.State == huh.StateAborted || errors.Is(err, huh.ErrUserAborted) {
		return installationCancelled(menu.language)
	}
	return err
}

type openingForm struct {
	form  *huh.Form
	title lipgloss.Style
	intro string
	frame int
}

type diamondTick struct{}

func nextDiamondFrame() tea.Cmd {
	return tea.Tick(180*time.Millisecond, func(time.Time) tea.Msg { return diamondTick{} })
}

func (screen *openingForm) Init() tea.Cmd {
	return tea.Batch(screen.form.Init(), nextDiamondFrame())
}

func (screen *openingForm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(diamondTick); ok {
		screen.frame++
		if screen.frame < 6 && screen.form.State == huh.StateNormal {
			return screen, nextDiamondFrame()
		}
		return screen, nil
	}
	_, cmd := screen.form.Update(msg)
	return screen, cmd
}

func (screen *openingForm) header(diamond string) string {
	return "\n" + screen.title.Render(diamond+" LITESPEC  "+version) + "\n" + screen.intro
}

func (screen *openingForm) View() string {
	if screen.form.State != huh.StateNormal {
		return ""
	}
	diamond := "◆"
	if screen.frame%2 == 1 {
		diamond = " "
	}
	return screen.header(diamond) + screen.form.View()
}

func (menu terminal) choose(title, description, prompt string, options []string, selected int, invalid string) (int, error) {
	if menu.interactive {
		items := make([]huh.Option[int], len(options))
		for i, label := range options {
			items[i] = huh.NewOption(label, i)
		}
		choice := max(0, selected)
		keys := menu.text(
			"↑ ↓ Moverse    Enter Elegir    Esc Cancelar",
			"↑ ↓ Move    Enter Choose    Esc Cancel",
		)
		if description != "" {
			description += "\n"
		}
		field := huh.NewSelect[int]().Title(title).Description(description + keys).
			Options(items...).Value(&choice).Filtering(false)
		if description == "" {
			field.Height(menu.optionsHeight(len(options)))
		}
		err := menu.form(field)
		return choice, err
	}
	fmt.Fprintln(menu.out, title)
	if description != "" {
		fmt.Fprintln(menu.out, description)
	}
	for i, option := range options {
		fmt.Fprintf(menu.out, "%2d) %s\n", i+1, option)
	}
	answer, err := menu.ask(prompt)
	if err != nil {
		return 0, err
	}
	if answer == "" && selected >= 0 {
		return selected, nil
	}
	index, err := strconv.Atoi(answer)
	if err != nil || index < 1 || index > len(options) || strconv.Itoa(index) != answer {
		return 0, errors.New(invalid)
	}
	return index - 1, nil
}

func (menu terminal) optionsHeight(count int) int {
	height := min(count+3, 11)
	if menu.height > 0 {
		height = min(height, max(4, menu.height-4))
	}
	return height
}

// chooseAgents starts with marked selected; in plain mode Enter keeps them.
func (menu terminal) chooseAgents(options []string, marked []int) ([]int, error) {
	title := menu.text("Elegí los agentes que querés instalar", "Choose the agents to install")
	var choices []int
	if menu.interactive {
		items := make([]huh.Option[int], len(options))
		for i, label := range options {
			items[i] = huh.NewOption(label, i).Selected(slices.Contains(marked, i))
		}
		field := huh.NewMultiSelect[int]().Title(title).Description(menu.text(
			"↑ ↓ Moverse    [Espacio] Marcar    [Enter] Confirmar    [Esc] Cancelar",
			"↑ ↓ Move    [Space] Mark    [Enter] Confirm    [Esc] Cancel",
		)).Options(items...).Value(&choices).Filterable(false).Height(menu.optionsHeight(len(options))).
			Validate(func(selected []int) error {
				if len(selected) == 0 {
					return errors.New(menu.text("Marcá al menos un agente", "Mark at least one agent"))
				}
				return nil
			})
		err := menu.form(field)
		return choices, err
	}

	fmt.Fprintln(menu.out, title)
	for i, option := range options {
		fmt.Fprintf(menu.out, "%2d) %s\n", i+1, option)
	}
	prompt := menu.text("Agentes (ej. 1,2,4)", "Agents (e.g. 1,2,4)")
	if len(marked) > 0 {
		numbers := make([]string, len(marked))
		for i, index := range marked {
			numbers[i] = strconv.Itoa(index + 1)
		}
		prompt += fmt.Sprintf(menu.text(" [Enter = %s]", " [Enter = %s]"), strings.Join(numbers, ","))
	}
	answer, err := menu.ask(prompt)
	if err != nil {
		return nil, err
	}
	if answer == "" && len(marked) > 0 {
		return slices.Clone(marked), nil
	}
	selected := make([]bool, len(options))
	for number := range strings.SplitSeq(answer, ",") {
		number = strings.TrimSpace(number)
		index, err := strconv.Atoi(number)
		if err != nil || index < 1 || index > len(options) || strconv.Itoa(index) != number {
			return nil, errors.New(menu.text("elegí uno o más números de la lista, separados por comas", "choose one or more numbers from the list, separated by commas"))
		}
		selected[index-1] = true
	}
	for index, marked := range selected {
		if marked {
			choices = append(choices, index)
		}
	}
	return choices, nil
}

func (menu terminal) ask(label string) (string, error) {
	if menu.interactive {
		var answer string
		field := huh.NewInput().Title(label).Prompt("› ").
			Description(menu.text("Enter Continuar    Esc Cancelar", "Enter Continue    Esc Cancel")).Value(&answer)
		err := menu.form(field)
		return strings.TrimSpace(answer), err
	}
	fmt.Fprint(menu.out, label+": ")
	if !menu.scanner.Scan() {
		if err := menu.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(menu.scanner.Text()), nil
}
