package main

import (
	"strings"
	"testing"
)

func Test0698WordSpacing(t *testing.T) {
	head := "<w:document xmlns:w=\"urn:w\"><w:body>"
	tail := "</w:body></w:document>"
	table := "<w:tbl><w:tr><w:tc><w:p/></w:tc></w:tr></w:tbl>"
	note := "<w:p><w:r><w:t>Примечание: текст</w:t></w:r></w:p>"
	draw := "<w:p><w:r><w:drawing/></w:r></w:p>"
	cap := "<w:p><w:r><w:t>Рисунок 1. Схема</w:t></w:r></w:p>"
	next := "<w:p><w:r><w:t>Следующий текст</w:t></w:r></w:p>"
	doc := word698Spacing(head + table + note + draw + cap + next + tail)
	if !strings.Contains(doc, table+note) || !strings.Contains(doc, draw+cap) || strings.Count(doc, "w:line=\"240\"") != 2 {
		t.Fatal(doc)
	}
	// Exact intermediate-height case discussed for 0.69.8.
	height := wind697HeightCondition(WindInput{Height: 20}, 12)
	for _, s := range []string{"12 < 20 ≤ 24", "h−d = 20−12 = 8 м", "zₑ = d = 12 м", "zₑ = h = 20 м"} {
		if !strings.Contains(height, s) {
			t.Fatal("height explanation", height, s)
		}
	}
	if word698Spacing(doc) != doc {
		t.Fatal("duplicate spacing")
	}
}
