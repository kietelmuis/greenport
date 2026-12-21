package proposal

import (
	_ "embed"
	"html/template"
	"maps"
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
func render(values, links map[string]string) (string, string, error) {
	var text, html strings.Builder

	for _, item := range fields {
		if values[item.key] != "" {
			text.WriteString(item.label + ":\n" + values[item.key] + "\n\n")
		}
	}

	if links["confirm_link"] != "" {
		text.WriteString("Bevestigen en plaatsen:\n" + links["confirm_link"] + "\n")
	}

	data := maps.Clone(values)
	maps.Copy(data, links)
	err := mailTemplate.Execute(&html, data)

	return text.String(), html.String(), err
}
