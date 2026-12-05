package main

import (
	"encoding/xml"
	"strings"
)

// Insert exactly one blank line after body tables and after drawings with
// their captions. Keep adjacent notes/captions with the preceding object.
// Preserve original XML bytes (including equations and namespaces).
func word698Spacing(doc string) string {
	type element struct {
		start, end               int
		kind, text               string
		drawing, math, pageBreak bool
	}
	var parts []element
	depth, body := 0, -1
	var current element
	textDepth := -1
	d := xml.NewDecoder(strings.NewReader(doc))
	for {
		before := int(d.InputOffset())
		t, err := d.RawToken()
		if err != nil {
			break
		}
		switch tok := t.(type) {
		case xml.StartElement:
			depth++
			if tok.Name.Space == "w" && tok.Name.Local == "body" {
				body = depth
			}
			if body >= 0 && depth == body+1 {
				current = element{start: before, kind: tok.Name.Local}
			}
			if body >= 0 && depth > body+1 {
				if tok.Name.Space == "w" && tok.Name.Local == "t" {
					textDepth = depth
				}
				if tok.Name.Space == "w" && (tok.Name.Local == "drawing" || tok.Name.Local == "pict") {
					current.drawing = true
				}
				if tok.Name.Space == "m" && tok.Name.Local == "oMath" {
					current.math = true
				}
				if tok.Name.Space == "w" && tok.Name.Local == "br" {
					current.pageBreak = true
				}
			}
		case xml.CharData:
			if textDepth >= 0 {
				current.text += string(tok)
			}
		case xml.EndElement:
			if depth == textDepth {
				textDepth = -1
			}
			if body >= 0 && depth == body+1 {
				current.end = int(d.InputOffset())
				parts = append(parts, current)
			}
			if depth == body {
				body = -1
			}
			depth--
		}
	}
	note := func(p element) bool {
		s := strings.TrimSpace(p.text)
		return p.kind == "p" && (strings.HasPrefix(s, "Примечание") || strings.HasPrefix(s, "Примечания"))
	}
	caption := func(p element) bool {
		s := strings.TrimSpace(p.text)
		return p.kind == "p" && (strings.HasPrefix(s, "Рисунок ") || strings.HasPrefix(s, "Рис. "))
	}
	empty := func(p element) bool {
		return p.kind == "p" && strings.TrimSpace(p.text) == "" && !p.drawing && !p.math && !p.pageBreak
	}
	const blank = "<w:p><w:pPr><w:spacing w:before=\"0\" w:after=\"0\" w:line=\"240\" w:lineRule=\"auto\"/><w:rPr><w:sz w:val=\"20\"/></w:rPr></w:pPr></w:p>"
	var out strings.Builder
	last := 0
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if p.kind != "tbl" && !p.drawing && !caption(p) {
			continue
		}
		j := i
		for j+1 < len(parts) && (note(parts[j+1]) || (p.drawing && caption(parts[j+1]))) {
			j++
		}
		if j+1 < len(parts) && !empty(parts[j+1]) && parts[j+1].kind != "sectPr" {
			pos := parts[j].end
			out.WriteString(doc[last:pos])
			out.WriteString(blank)
			last = pos
		}
		i = j
	}
	out.WriteString(doc[last:])
	return out.String()
}
