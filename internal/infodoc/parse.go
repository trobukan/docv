package infodoc

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Document struct {
	Start string
	Nodes map[string]Node
}

type Node struct {
	Text, Next, Prev, Up string
}

var (
	ErrSplit   = errors.New("manual Info dividido en varios archivos")
	headerKey  = regexp.MustCompile(`(?:^|[,\t])[ \t]*(File|Node|Next|Prev|Previous|Up):[ \t]*`)
	annotation = regexp.MustCompile(`(?s)\x00\x08\[.*?\x00\x08\]`)
)

// Parse lee los nodos de un manual GNU Info UTF-8 de un solo archivo.
func Parse(source string) (Document, error) {
	if !utf8.ValidString(source) {
		return Document{}, errors.New("manual Info sin texto UTF-8 válido")
	}
	document := Document{Nodes: make(map[string]Node)}
	// El primer bloque es el preámbulo; los registros empiezan con el separador.
	_, records, _ := strings.Cut(source, "\x1f")
	for record := range strings.SplitSeq(records, "\x1f") {
		header, body, _ := strings.Cut(strings.TrimLeft(record, "\n\r\f"), "\n")
		if strings.TrimSpace(header) == "Indirect:" {
			return Document{}, ErrSplit
		}
		if !strings.HasPrefix(header, "File:") {
			continue
		}
		name, node := parseHeader(header)
		if name == "" {
			continue
		}
		if _, exists := document.Nodes[name]; exists {
			continue
		}
		node.Text = strings.Trim(annotation.ReplaceAllLiteralString(body, ""), "\r\n")
		document.Nodes[name] = node
		if document.Start == "" || name == "Top" {
			document.Start = name
		}
	}
	if document.Start == "" {
		return Document{}, errors.New("manual Info sin nodos")
	}
	return document, nil
}

func parseHeader(header string) (string, Node) {
	var name string
	var node Node
	fields := headerKey.FindAllStringSubmatchIndex(header, -1)
	for i, field := range fields {
		end := len(header)
		if i+1 < len(fields) {
			end = fields[i+1][0]
		}
		value := strings.TrimSpace(header[field[1]:end])
		switch header[field[2]:field[3]] {
		case "Node":
			name = value
		case "Next":
			node.Next = value
		case "Prev", "Previous":
			node.Prev = value
		case "Up":
			node.Up = value
		}
	}
	return name, node
}
