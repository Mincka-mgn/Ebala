package main

import (
	"fmt"
	"strings"
)

func word06913TableTitle(n int, title string) string {
	return pBold(fmt.Sprintf("Таблица %d. %s", n, title))
}
func word06913Keep(p string) string {
	return strings.Replace(p, "<w:p>", "<w:p><w:pPr><w:keepNext/><w:keepLines/></w:pPr>", 1)
}
func word06913Figure(pic string, n int, title string) string {
	pic = snow693ImageCenter(pic, true)
	pic = strings.Replace(pic, "<w:jc", "<w:spacing w:before=\"0\" w:after=\"0\"/><w:jc", 1)
	return pic + strings.Replace(pText(fmt.Sprintf("Рисунок %d. %s", n, title)), "<w:p>", "<w:p><w:pPr><w:keepLines/><w:spacing w:before=\"0\" w:after=\"0\"/><w:jc w:val=\"center\"/></w:pPr>", 1)
}
