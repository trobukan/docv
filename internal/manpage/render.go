package manpage

import (
	"errors"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Page struct {
	Title  string
	Blocks []Block
}

type Block struct {
	Kind, Text string
	Anchor     string
}

var (
	section   = regexp.MustCompile(`^\.(?:[0-9](?:[a-zA-Z][a-zA-Z0-9]*)?|[ln])$`)
	arguments = regexp.MustCompile(`"[^"]*"|[^ \t]+`)
	font      = regexp.MustCompile(`\\f(?:\[[^\]]*\]|\(..|.)`)
	escapes   = strings.NewReplacer(
		`\-`, "-", `\&`, "", `\c`, "", `\,`, "", `\/`, "", `\~`, " ", `\ `, " ", `\e`, `\`, `\\`, `\`,
		`\(em`, "—", `\(en`, "–", `\(bu`, "•", `\(aq`, "'", `\(dq`, `"`,
		`\[em]`, "—", `\[en]`, "–", `\[bu]`, "•", `\[aq]`, "'", `\[dq]`, `"`,
	)
)

func IsName(name string) bool {
	base := path.Base(name)
	ext := path.Ext(base)
	return base != ext && section.MatchString(ext)
}

// Parse interpreta un subconjunto de man y mdoc como bloques de texto.
// Las solicitudes de roff ajenas al formato representado se omiten.
func Parse(source string) (Page, error) {
	if !utf8.ValidString(source) || strings.ContainsRune(source, 0) {
		return Page{}, errors.New("manual sin texto UTF-8 válido")
	}

	var page Page
	var body strings.Builder
	var pending, endDefinition, name string
	var example bool
	flush := func() {
		kind, text := "paragraph", body.String()
		if example {
			kind, text = "example", strings.TrimSuffix(text, "\n")
		}
		if text != "" {
			page.Blocks = append(page.Blocks, Block{Kind: kind, Text: text})
		}
		body.Reset()
	}
	addText := func(text string) {
		text = escapes.Replace(font.ReplaceAllLiteralString(text, ""))
		if pending != "" {
			if text = strings.TrimSpace(text); text != "" {
				page.Blocks = append(page.Blocks, Block{Kind: pending, Text: text})
				pending = ""
			}
			return
		}
		if example {
			body.WriteString(text)
			body.WriteByte('\n')
			return
		}
		if text = strings.TrimSpace(text); text == "" {
			flush()
			return
		}
		if body.Len() != 0 {
			body.WriteByte(' ')
		}
		body.WriteString(text)
	}

	for line := range strings.SplitSeq(source, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if endDefinition != "" {
			if strings.TrimSpace(line) == "."+endDefinition {
				endDefinition = ""
			}
			continue
		}
		if !strings.HasPrefix(line, ".") && !strings.HasPrefix(line, "'") {
			if page.Title != "" {
				addText(line)
			}
			continue
		}
		request := strings.TrimSpace(line[1:])
		if before, _, ok := strings.Cut(request, `\"`); ok {
			request = strings.TrimSpace(before)
		}
		split := strings.IndexAny(request, " \t")
		macro, args := request, ""
		if split >= 0 {
			macro, args = request[:split], strings.TrimSpace(request[split+1:])
		}

		switch macro {
		case "de", "am", "ig":
			endDefinition = "."
			fields := strings.Fields(args)
			if macro == "ig" && len(fields) == 1 {
				endDefinition = fields[0]
			} else if len(fields) >= 2 {
				endDefinition = fields[1]
			}
			continue
		case "TH", "Dt":
			fields := macroArgs(args)
			if page.Title == "" && len(fields) >= 2 && fields[0] != "" && fields[1] != "" {
				name = escapes.Replace(fields[0])
				page.Title = name + "(" + escapes.Replace(fields[1]) + ")"
			}
			continue
		}
		if page.Title == "" {
			continue
		}

		switch macro {
		case "SH", "Sh", "SS", "Ss":
			flush()
			example = false
			pending = "section"
			if macro == "SS" || macro == "Ss" {
				pending = "subsection"
			}
			if args != "" {
				addText(strings.Join(macroArgs(args), " "))
			}
		case "P", "PP", "LP", "Pp", "HP", "br", "sp", "RS", "RE", "Bl", "El":
			flush()
			pending = ""
		case "TP", "TQ":
			flush()
			pending = "option"
		case "IP", "It":
			flush()
			pending = ""
			if fields := macroArgs(args); len(fields) > 0 {
				pending = "option"
				if macro == "IP" {
					addText(fields[0])
				} else {
					addText(mdocText(fields))
				}
			}
		case "EX", "nf", "SY", "Bd":
			flush()
			pending = ""
			example = macro != "Bd" || strings.Contains(args, "-literal") || strings.Contains(args, "-unfilled")
			if macro == "SY" && args != "" {
				addText(strings.Join(macroArgs(args), " "))
			}
		case "EE", "fi", "YS", "Ed":
			flush()
			example = false
		case "Dl", "D1":
			flush()
			if args != "" {
				page.Blocks = append(page.Blocks, Block{Kind: "example", Text: escapes.Replace(mdocText(macroArgs(args)))})
			}
		case "B", "I", "SM", "SB":
			addText(strings.Join(macroArgs(args), " "))
		case "BI", "BR", "IB", "IR", "RB", "RI":
			addText(strings.Join(macroArgs(args), ""))
		case "OP", "Op":
			addText("[" + mdocText(macroArgs(args)) + "]")
		case "Nm":
			if args == "" {
				args = name
			}
			addText(strings.Join(macroArgs(args), " "))
		case "Nd":
			addText("— " + args)
		case "Fl", "Xr", "Ar", "Cm", "Ic", "Pa", "Li", "Va", "Ev", "Em", "Sy", "Dq", "Sq":
			addText(mdocText(append([]string{macro}, macroArgs(args)...)))
		}
	}
	flush()
	if page.Title == "" || len(page.Blocks) == 0 {
		return Page{}, errors.New("manual sin cabecera o contenido reconocido")
	}
	headings := make(map[string]int)
	for i := range page.Blocks {
		block := &page.Blocks[i]
		if block.Kind == "section" || block.Kind == "subsection" {
			slug := strings.Join(strings.Fields(strings.ToLower(block.Text)), "-")
			headings[slug]++
			block.Anchor = "man-section-" + strconv.Itoa(headings[slug]) + "-" + slug
		}
	}
	return page, nil
}

func macroArgs(args string) []string {
	fields := arguments.FindAllString(args, -1)
	for i, field := range fields {
		fields[i] = strings.Trim(field, `"`)
	}
	return fields
}

func mdocText(fields []string) string {
	if len(fields) >= 3 && fields[0] == "Xr" {
		return fields[1] + "(" + fields[2] + ")" + strings.Join(fields[3:], " ")
	}
	var text strings.Builder
	space := false
	for i := 0; i < len(fields); i++ {
		word := fields[i]
		switch word {
		case "Fl":
			word = "-"
			if i+1 < len(fields) {
				i++
				word += fields[i]
			}
		case "Ns":
			space = false
			continue
		case "Ar", "Cm", "Ic", "Pa", "Li", "Va", "Ev", "Em", "Sy", "Dq", "Sq", "No":
			// Estas marcas acompañan al texto que sigue.
			continue
		}
		if space && !(len(word) == 1 && strings.ContainsAny(word, ".,;:!?)]")) {
			text.WriteByte(' ')
		}
		text.WriteString(word)
		space = text.Len() > 0
	}
	return text.String()
}
