package markdown

import (
	"bytes"
	"html/template"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

var converter = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(codeRenderer{}, 500))),
)

// Render convierte Markdown en HTML sin habilitar HTML crudo ni URL peligrosas.
func Render(source []byte) (template.HTML, error) {
	var out bytes.Buffer
	if err := converter.Convert(source, &out); err != nil {
		return "", err
	}
	return template.HTML(out.String()), nil
}
