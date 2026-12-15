package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func excel051Parts(t *testing.T, path string) map[string]string {
	t.Helper()
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	entries := map[string]string{}
	for _, f := range z.File {
		if !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		rd, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(rd)
		if e != nil {
			t.Fatal(e)
		}
		rd.Close()
		entries[f.Name] = string(b)
	}
	return entries
}

func mapValues051(m map[string]string) []string {
	v := make([]string, 0, len(m))
	for key, item := range m {
		v = append(v, fmt.Sprintf("%s:%s", key, item))
	}
	return v
}

var _ = os.ErrNotExist
