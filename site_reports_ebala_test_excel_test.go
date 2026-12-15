//go:build ebala_test_excel

// Deferred tests. See TEST_GROUPS.md for activation and review conditions.
package main

import (
	"archive/zip"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSiteReportsSeparateDeferredExcel(t *testing.T) {
	for _, s := range []Site{climateFromRecord(pickCity(t, "Казань")), {Region: "Краснодарский край", Place: "Горная площадка", SnowZone: "II", SnowGround: 1, WindZone: "VI", MountainID: "krasnodar_other", ElevationM: 800}} {
		for _, ext := range []string{"xlsx", "docx"} {
			dst := filepath.Join(t.TempDir(), "site."+ext)
			var e error
			if ext == "xlsx" {
				e = ExportSiteExcel(s, dst)
			} else {
				e = ExportSiteWord(s, dst)
			}
			if e != nil {
				t.Fatal(e)
			}
			z, e := zip.OpenReader(dst)
			if e != nil {
				t.Fatal(e)
			}
			for _, f := range z.File {
				if strings.HasSuffix(f.Name, ".xml") {
					c, e := f.Open()
					if e != nil {
						t.Fatal(e)
					}
					dec := xml.NewDecoder(c)
					for {
						if _, e = dec.Token(); e != nil {
							break
						}
					}
					c.Close()
					if e != nil && e.Error() != "EOF" {
						t.Fatalf("bad %s xml: %v", f.Name, e)
					}
				}
			}
			z.Close()
			data, _ := os.ReadFile(dst)
			if len(data) < 1000 {
				t.Fatal("too small")
			}
			if ext == "xlsx" {
				z, _ := zip.OpenReader(dst)
				for _, f := range z.File {
					if f.Name == "xl/worksheets/sheet1.xml" {
						c, _ := f.Open()
						raw, _ := os.ReadFile(dst)
						_ = raw
						buf := make([]byte, f.UncompressedSize64)
						n, _ := c.Read(buf)
						_ = n
						c.Close()
					}
				}
				z.Close()
			}
		}
	}
}
