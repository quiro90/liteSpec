package ui

// Language selects the texts of the installer. The zero value means Spanish.
type Language string

const (
	Spanish Language = "es"
	English Language = "en"
)

// Text returns the version of a message in the language.
func (lang Language) Text(es, en string) string {
	if lang == English {
		return en
	}
	return es
}

// Cancelled is the error returned when the person leaves a menu.
type Cancelled Language

func (cancelled Cancelled) Error() string {
	return Language(cancelled).Text("instalación cancelada", "installation cancelled")
}
