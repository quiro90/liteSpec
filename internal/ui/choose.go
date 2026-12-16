package ui

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Question is a list of options to choose from. Prompt is the label of the
// numbered version, used when the terminal is not interactive.
type Question struct {
	Title   string
	Prompt  string
	Options []string
}

// Choose returns the index of one option; the first one is the default.
func (t *Terminal) Choose(q Question) (int, error) {
	if t.Interactive {
		m := t.newMenu(q, t.Text(
			"↑ ↓ Moverse    [Enter] Elegir    [Esc] Cancelar",
			"↑ ↓ Move    [Enter] Choose    [Esc] Cancel",
		))
		err := t.runMenu(m)
		return m.cursor, err
	}

	t.printOptions(q)
	answer, err := t.Ask(q.Prompt)
	if err != nil || answer == "" {
		return 0, err
	}
	index, ok := optionIndex(answer, len(q.Options))
	if !ok {
		return 0, errors.New(t.Text("opción inválida: elegí un número de la lista", "invalid option: choose a number from the list"))
	}
	return index, nil
}

// ChooseMany returns the indexes of one or more options, in order. The marked
// ones come selected; in the numbered version Enter keeps them.
func (t *Terminal) ChooseMany(q Question, marked []int) ([]int, error) {
	selected := make([]bool, len(q.Options))
	if t.Interactive {
		for _, index := range marked {
			selected[index] = true
		}
		m := t.newMenu(q, t.Text(
			"↑ ↓ Moverse    [Espacio] Marcar    [Enter] Confirmar    [Esc] Cancelar",
			"↑ ↓ Move    [Space] Mark    [Enter] Confirm    [Esc] Cancel",
		))
		m.marked = selected
		m.required = t.Text("Marcá al menos una opción con [Espacio]", "Mark at least one option with [Space]")
		err := t.runMenu(m)
		return indexes(selected), err
	}

	t.printOptions(q)
	prompt := q.Prompt
	if len(marked) > 0 {
		numbers := make([]string, len(marked))
		for i, index := range marked {
			numbers[i] = strconv.Itoa(index + 1)
		}
		prompt += fmt.Sprintf(" [Enter = %s]", strings.Join(numbers, ","))
	}
	answer, err := t.Ask(prompt)
	if err != nil {
		return nil, err
	}
	if answer == "" && len(marked) > 0 {
		return slices.Clone(marked), nil
	}
	for number := range strings.SplitSeq(answer, ",") {
		index, ok := optionIndex(strings.TrimSpace(number), len(q.Options))
		if !ok {
			return nil, errors.New(t.Text(
				"elegí uno o más números de la lista, separados por comas",
				"choose one or more numbers from the list, separated by commas",
			))
		}
		selected[index] = true
	}
	return indexes(selected), nil
}

func (t *Terminal) printOptions(q Question) {
	fmt.Fprintln(t, q.Title)
	for i, option := range q.Options {
		fmt.Fprintf(t, "%2d) %s\n", i+1, option)
	}
}

// optionIndex converts a number typed by the person (from 1) to an index.
func optionIndex(answer string, count int) (int, bool) {
	number, err := strconv.Atoi(answer)
	if err != nil || number < 1 || number > count || strconv.Itoa(number) != answer {
		return 0, false
	}
	return number - 1, true
}

func indexes(selected []bool) []int {
	var found []int
	for index, yes := range selected {
		if yes {
			found = append(found, index)
		}
	}
	return found
}
