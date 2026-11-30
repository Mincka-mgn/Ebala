//go:build windows

package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
	"time"
)

func Test067PreviewCache(t *testing.T) {
	v := snowInputSketch{shape: "gable", span: "24", width: "30", height: "8", slope: "15", angle: true}
	s := time.Now()
	want, e := snowInputGeometryImage(v)
	if e != nil {
		t.Fatal(e)
	}
	cold := time.Since(s)
	got, e := snowPreviewGeometry(v)
	if e != nil || !bytes.Equal(want, got) {
		t.Fatal("cached preview differs from original")
	}
	s = time.Now()
	for i := 0; i < 10; i++ {
		b, e := snowPreviewGeometry(v)
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal("cache hit differs")
		}
	}
	hit := time.Since(s) / 10
	v.span = "25"
	changed, e := snowPreviewGeometry(v)
	if e != nil || bytes.Equal(got, changed) {
		t.Fatal("changed span did not refresh picture")
	}
	dib, ok := snowDecodeDIB(got)
	if !ok {
		t.Fatal("decode")
	}
	key := sha256.Sum256(got)
	snowDIBCache.put(key, dib, len(dib.bits))
	cached, ok := snowDIBCache.get(key)
	if !ok || cached.w != dib.w || cached.h != dib.h || !bytes.Equal(cached.bits, dib.bits) {
		t.Fatal("DIB changed")
	}
	var c = snowPreviewCache[int, []byte]{limit: 8}
	for i := 0; i < 12; i++ {
		c.put(i, []byte{byte(i)}, 1)
	}
	if len(c.entries) != 8 || c.bytes != 8 {
		t.Fatal("cache not bounded")
	}
	if _, ok := c.get(0); ok {
		t.Fatal("old entry retained")
	}
	if b, ok := c.get(11); !ok || b[0] != 11 {
		t.Fatal("recent entry missing")
	}
	t.Logf("CAD render cold %v; exact cache hit avg %v", cold, hit)
}
