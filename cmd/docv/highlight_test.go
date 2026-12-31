package main

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"testing"
)

func TestHighlight(t *testing.T) {
	code := "func main() {\n\tprintln(\"<script>&\")\n}\n"
	tags := regexp.MustCompile(`</?span[^>]*>`)
	for _, lang := range []string{"go", "unknown-docv", ""} {
		var out bytes.Buffer
		if err := markdown.Convert([]byte("```"+lang+"\n"+code+"```\n"), &out); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		if strings.Contains(body, "<script>") || strings.Contains(body, "<span") != (lang == "go") {
			t.Errorf("%q: resaltado o escape incorrecto: %s", lang, body)
		}
		_, content, _ := strings.Cut(body, "<code")
		_, content, _ = strings.Cut(content, ">")
		content, _, _ = strings.Cut(content, "</code>")
		if got := html.UnescapeString(tags.ReplaceAllString(content, "")); got != code {
			t.Errorf("%q: texto copiado %q, esperado %q", lang, got, code)
		}
	}
}

func TestLargeCodeBlock(t *testing.T) {
	code := strings.Repeat("<x>", 22000)
	if highlight("html", code) != html.EscapeString(code) {
		t.Fatal("se esperaba texto plano escapado")
	}
}
