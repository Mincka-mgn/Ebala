//go:build ebala_dev

package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed HelpSource/test_labels.tsv
var devTestLabelSource string
var devTestCatalog = devParseTestLabels(devTestLabelSource)

func devParseTestLabels(src string) map[string][]string {
	out := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(strings.TrimPrefix(src, "\ufeff")), "\n") {
		p := strings.SplitN(strings.TrimSpace(line), "\t", 3)
		if len(p) != 3 {
			panic("invalid test label: " + line)
		}
		n, e := strconv.Atoi(p[1])
		if e != nil || n != len(out[p[0]])+1 || p[2] == "" {
			panic("invalid test label: " + line)
		}
		out[p[0]] = append(out[p[0]], p[2])
	}
	return out
}
func devTestTitles(key string, count int) []string {
	k := key
	if p := strings.Split(key, "/"); len(p) == 3 && p[0] == "snow" {
		k = p[1]
	}
	src := devTestCatalog[k]
	if p := strings.Split(key, "/"); len(p) == 3 && p[0] == "snow" && p[2] != "none" {
		src = make([]string, count)
		for i := range src {
			src[i] = "Левое выше, разные размеры"
			if i%2 == 1 {
				src[i] = "Правое выше, разные размеры"
			}
		}
		if count > 1 {
			src[1] = "Правое выше, левое — навес"
		}
		if count > 2 {
			src[2] = "Левое выше, правое — навес"
		}
	}
	out := make([]string, 0, count+1)
	for i := 0; i < count; i++ {
		title := fmt.Sprintf("Тест %d", i+1)
		if i < len(src) {
			title += " — " + src[i]
		}
		out = append(out, title)
	}
	return append(out, "Случайный тест")
}
func devTestShort(n, count int) string {
	if n > count {
		return "Случайный тест"
	}
	return fmt.Sprintf("Тест %d", n)
}
func (c devTestCounters) nextChoice(key string, count int) int {
	n := c[key] + 1
	if n > count+1 {
		n = count + 1
	}
	if n < 1 {
		n = 1
	}
	return n
}
func (c devTestCounters) choose(key string, n, count int) {
	if n >= 1 && n <= count+1 {
		c[key] = n - 1
	}
}
func (c devTestCounters) takeChoice(key string, count int) int {
	n := c.nextChoice(key, count)
	c[key] = n
	if n > count {
		c[key] = count
	}
	return n
}
