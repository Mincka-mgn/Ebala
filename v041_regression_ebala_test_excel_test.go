//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"strings"
	"testing"
)

func Test041ExcelRowOrderAndNoDuplicates(t *testing.T) {
	unsorted := tempExcelRow(1, "header") + tempExcelRow(9, "9") + tempExcelRow(3, "3")
	ordered, err := orderExcelSheetRows(unsorted)
	if err != nil || strings.Index(ordered, `r="3"`) > strings.Index(ordered, `r="9"`) {
		t.Fatalf("order: %v %s", err, ordered)
	}
	if _, err = orderExcelSheetRows(tempExcelRow(2, "a") + tempExcelRow(2, "b")); err == nil {
		t.Fatal("duplicate row accepted")
	}
}
