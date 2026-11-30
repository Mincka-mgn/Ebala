//go:build windows

package main

import "sync"

// UI-only bounded LRU: the same exact input is rendered once across repeated
// Win32 paints. Every changed input, orientation, or gap is a different key.
// Failed renders are never cached. Calculations and Word images are untouched.
type snowCacheEntry[K comparable, V any] struct {
	key   K
	value V
	size  int
}

type snowPreviewCache[K comparable, V any] struct {
	mu           sync.Mutex
	entries      []snowCacheEntry[K, V]
	bytes, limit int
}

func (c *snowPreviewCache[K, V]) get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, e := range c.entries {
		if e.key == key {
			copy(c.entries[1:i+1], c.entries[:i])
			c.entries[0] = e
			return e.value, true
		}
	}
	var zero V
	return zero, false
}

func (c *snowPreviewCache[K, V]) put(key K, value V, size int) {
	if size > c.limit {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, e := range c.entries {
		if e.key == key {
			c.bytes -= e.size
			copy(c.entries[i:], c.entries[i+1:])
			c.entries[len(c.entries)-1] = snowCacheEntry[K, V]{}
			c.entries = c.entries[:len(c.entries)-1]
			break
		}
	}
	for len(c.entries) >= 8 || c.bytes+size > c.limit {
		i := len(c.entries) - 1
		c.bytes -= c.entries[i].size
		c.entries[i] = snowCacheEntry[K, V]{}
		c.entries = c.entries[:i]
	}
	c.entries = append(c.entries, snowCacheEntry[K, V]{})
	copy(c.entries[1:], c.entries[:len(c.entries)-1])
	c.entries[0] = snowCacheEntry[K, V]{key, value, size}
	c.bytes += size
}

type snowPreviewKey struct {
	left, right snowInputSketch
	gap         string
	pair        bool
}

type snowPreviewDIB struct {
	w, h int
	bits []byte
}

var snowPNGCache = snowPreviewCache[snowPreviewKey, []byte]{limit: 8 << 20}
var snowDIBCache = snowPreviewCache[[32]byte, snowPreviewDIB]{limit: 32 << 20}

func snowPreviewGeometry(v snowInputSketch) ([]byte, error) {
	key := snowPreviewKey{left: v}
	if b, ok := snowPNGCache.get(key); ok {
		return b, nil
	}
	b, e := snowInputGeometryImage(v)
	if e == nil {
		snowPNGCache.put(key, b, len(b))
	}
	return b, e
}

func snowPreviewPair(l, r snowInputSketch, gap string) ([]byte, error) {
	key := snowPreviewKey{left: l, right: r, gap: gap, pair: true}
	if b, ok := snowPNGCache.get(key); ok {
		return b, nil
	}
	b, e := snowCADPairOverview(l, r, gap)
	if e == nil {
		snowPNGCache.put(key, b, len(b))
	}
	return b, e
}

// The result painter previously required a CAD template; do not turn its
// missing-template error into a different geometry fallback.
func snowPreviewCAD(v snowInputSketch) ([]byte, error) {
	if snowCADTemplate(v.shape) == nil {
		return snowCADImage(v)
	}
	return snowPreviewGeometry(v)
}
