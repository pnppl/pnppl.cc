package macros

import (
	"embed"
//	"log/slog"
	"strings"
//	"fmt"
	"regexp"

	. "github.com/emad-elsaid/xlog"
//	"git.sr.ht/~timetoplatypus/recfile"
)

//go:embed templates
var templates embed.FS

func init() {
	loadMacros()
	RegisterExtension(Macros{})
}

type Macros struct{}

func (Macros) Name() string { return "macros" }
func (Macros) Init() {
	RegisterPreprocessor(macroPreprocessor)
	RegisterTemplate(templates, "templates")
}

var macrosGlobal map[string]string
func loadMacros() {
	macros := make(map[string]string)
	var abbr, full string
	rec := LoadRecfile("macros")
	macroList := rec.RecordSets[0].Records
	for _, macro := range macroList {
		for _, field := range macro.Fields {
			switch field.Name {
				case "abbr":
					abbr = string(field.Value)
				case "full":
					full = string(field.Value)
			}
		}
		macros[abbr] = full
	}
	macrosGlobal = macros
}

func macroPreprocessor(c Markdown) Markdown {
	out := string(c)
	for abbr, full := range macrosGlobal {
		// uppercase
		fullUp := string(strings.ToUpper(string(full[0])) + full[1:])
		caps := regexp.MustCompile(`(^|\. |\n)` + abbr)
		out = string(caps.ReplaceAll([]byte(out), []byte(`${1}` + fullUp)))
		// lowercase
		out = strings.ReplaceAll(out, abbr, full)
	}
	return Markdown(out)
}
