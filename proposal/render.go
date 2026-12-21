package proposal

import (
	_ "embed"
	"html/template"
	"slices"
	"strings"
)

//go:embed mail.html
var mailHTML string

var mailTemplate = template.Must(template.New("mail").Option("missingkey=zero").Funcs(template.FuncMap{
	// list drops the answers that were left empty.
	"list": func(values ...string) []string {
		return slices.DeleteFunc(values, func(value string) bool { return value == "" })
	},
	"lines": func(value string) template.HTML {
		return template.HTML(strings.ReplaceAll(template.HTMLEscapeString(value), "\n", "<br>\n"))
	},
}).Parse(mailHTML))

// render returns the mail body as plain text and as HTML.
func render(values map[string]string) (string, string, error) {
	var text, html strings.Builder

	for _, item := range fields {
		if values[item.key] != "" {
			text.WriteString(item.label + ":\n" + values[item.key] + "\n\n")
		}
	}

	err := mailTemplate.Execute(&html, values)

	return text.String(), html.String(), err
}
