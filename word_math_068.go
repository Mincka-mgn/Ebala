package main

import (
	"math"
	"strconv"
	"strings"
)

// word68Number is for document presentation only. It never changes model values.
func word68Number(v float64, places int) string {
	if v == 0 {
		return "0"
	}
	s := decimalInput(v, places)
	if s == "0" || s == "-0" {
		return strings.ReplaceAll(strconv.FormatFloat(v, 'g', 4, 64), ".", ",")
	}
	return s
}

// word68Boundary keeps enough digits to distinguish values on different
// sides of an engineering comparison, even when normal rounding hides it.
func word68Boundary(a, b float64, places int) (string, string) {
	x, y := word68Number(a, places), word68Number(b, places)
	if a != b && x == y {
		for i := places + 1; i <= 15; i++ {
			x, y = word68Number(a, i), word68Number(b, i)
			if x != y {
				return x, y
			}
		}
		return strings.ReplaceAll(strconv.FormatFloat(a, 'g', -1, 64), ".", ","), strings.ReplaceAll(strconv.FormatFloat(b, 'g', -1, 64), ".", ",")
	}
	return x, y
}

// OMML mini-builder. Only escaped text and explicit structure are emitted.
// Formula templates are internal: @f{numerator}{denominator}, @s{base}{sub},
// @p{base}{power}, @r{radicand}, @d{parenthesised expression}.
func word68Math(s string) string {
	s = snow693EquationResult(s)
	r := []rune(s)
	i := 0
	var parse func(bool) string
	parse = func(group bool) string {
		var out, plain strings.Builder
		flush := func() {
			if plain.Len() > 0 {
				out.WriteString("<m:r><m:t xml:space=\"preserve\">" + esc(plain.String()) + "</m:t></m:r>")
				plain.Reset()
			}
		}
		read := func() string {
			if i >= len(r) || r[i] != '{' {
				panic("invalid internal OMML argument")
			}
			i++
			return parse(true)
		}
		for i < len(r) {
			ch := r[i]
			i++
			if ch == '}' && group {
				flush()
				return out.String()
			}
			if ch != '@' {
				plain.WriteRune(ch)
				continue
			}
			flush()
			if i >= len(r) {
				panic("invalid internal OMML operator")
			}
			op := r[i]
			i++
			a := read()
			switch op {
			case 'f':
				b := read()
				out.WriteString("<m:f><m:num>" + a + "</m:num><m:den>" + b + "</m:den></m:f>")
			case 's', 'p':
				b := read()
				tag, child := "sSub", "sub"
				if op == 'p' {
					tag, child = "sSup", "sup"
				}
				out.WriteString("<m:" + tag + "><m:e>" + a + "</m:e><m:" + child + ">" + b + "</m:" + child + "></m:" + tag + ">")
			case 'c':
				out.WriteString("<m:rad><m:deg><m:r><m:t>3</m:t></m:r></m:deg><m:e>" + a + "</m:e></m:rad>")
			case 'r':
				out.WriteString("<m:rad><m:radPr><m:degHide m:val=\"1\"/></m:radPr><m:deg/><m:e>" + a + "</m:e></m:rad>")
			case 'd':
				out.WriteString("<m:d><m:e>" + a + "</m:e></m:d>")
			default:
				panic("unknown internal OMML operator")
			}
		}
		if group {
			panic("unclosed internal OMML argument")
		}
		flush()
		return out.String()
	}
	return "<w:p><w:pPr><w:keepLines/><w:jc w:val=\"center\"/><w:spacing w:before=\"80\" w:after=\"80\"/></w:pPr><m:oMathPara><m:oMath>" + parse(false) + "</m:oMath></m:oMathPara></w:p>"
}

func word68Sign(a, b float64) string {
	if a < b {
		return "<"
	}
	if a > b {
		return ">"
	}
	return "="
}

func word68Close(a, b float64) bool { return math.Abs(a-b) <= 1e-9 }

func snow68MainMath(t string) string {
	return strings.Replace(word68Math(t), "</m:oMath>", "<m:r><m:t xml:space=\"preserve\">    (SNOW68_FORMULA)</m:t></m:r></m:oMath>", 1)
}

func snow68NumberBody(body string) string {
	for _, key := range []string{"SNOW68_TABLE", "SNOW68_FIGURE", "SNOW68_FORMULA"} {
		i := 1
		for strings.Contains(body, key) {
			body = strings.Replace(body, key, strconv.Itoa(i), 1)
			i++
		}
	}
	return body
}

func snow68FigureCaption(title string) string {
	return snowWordHeading("Рисунок SNOW68_FIGURE. " + title)
}
