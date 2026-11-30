package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func sample049() SnowCalc {
	s := defaultSnowCalc()
	s.Shape = "sphere_cone"
	s.Span = 18
	s.RoofHeight = 12
	s.H = 6
	s.SkylightWidth = 6
	s.Angle = 18
	s.BetaStep = 15
	s.Width = 18
	return s
}

func Test049ApprovedImagesAreExactlySupplied(t *testing.T) {
	for _, item := range []struct{ shape, file, hash string }{
		{"multi_gable", "snow_multi_gable_approved.png", "bef77c0ff0aba9499b1445d549b924a7f54e54ce9764d99772126513501185a7"},
	} {
		b, e := os.ReadFile(filepath.Join("Resources", "SnowRoofs", item.file))
		if e != nil {
			t.Fatal(e)
		}
		hash := sha256.Sum256(b)
		if hex.EncodeToString(hash[:]) != item.hash {
			t.Fatalf("changed approved image %s", item.file)
		}
		s := defaultSnowCalc()
		s.Shape = item.shape
		got, e := snowRoofImage(s)
		if e != nil {
			t.Fatal(e)
		}
		gotHash := sha256.Sum256(got)
		if gotHash != hash {
			t.Fatalf("%s uses another image", item.shape)
		}
	}
}
func zipFileText(t *testing.T, path, name string) string {
	t.Helper()
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == name {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				t.Fatal(e)
			}
			return string(b)
		}
	}
	t.Fatalf("missing %s in %s", name, path)
	return ""
}
