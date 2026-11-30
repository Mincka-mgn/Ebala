//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"strings"
	"testing"
)

func TestExcel054EscapedMultiLoadReferences(t *testing.T) {
	tests := []struct{ name, source, expected string }{
		{"snow inputs", "<f>&#39;Исходные данные&#39;!B3</f>", "<f>&#39;Исходные данные 14&#39;!B3</f>"},
		{"snow coefficients", "<f>&#39;Коэффициенты&#39;!$B$22</f>", "<f>&#39;Коэффициенты 14&#39;!$B$22</f>"},
		{"sphere geometry", "<f>&#39;Геометрия Б.15а&#39;!$B$5</f>", "<f>&#39;Геометрия Б.15а 14&#39;!$B$5</f>"},
		{"ice grid", "<f>&#39;Гололёд - сетка&#39;!D4</f>", "<f>&#39;Гололёд - сетка 14&#39;!D4</f>"},
		{"plain quotes", "<f>'Границы зон'!B3</f>", "<f>'Границы зон 14'!B3</f>"},
	}
	names := []string{"Исходные данные", "Коэффициенты", "Геометрия Б.15а", "Границы зон", "Гололёд - сетка"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := excelRenameOwnSheetRefs(tc.source, " 14", names...)
			if got != tc.expected {
				t.Fatalf("got %s; want %s", got, tc.expected)
			}
		})
	}
	input := "<f>&#39;Исходные данные 2&#39;!B3+'Исходные данные 7'!B4+'Временные - исходные'!B3</f>"
	if output := excelRenameOwnSheetRefs(input, " 14", names...); output != input {
		t.Fatalf("переписаны чужие ссылки: %s", output)
	}
	if output := excelRenameOwnSheetRefs("<f>&#39;Коэффициенты&#39;!B3</f>", "", names...); !strings.Contains(output, "&#39;Коэффициенты&#39;!") {
		t.Fatal("отдельный экспорт не должен менять ссылки")
	}
}
