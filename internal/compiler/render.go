package compiler

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The colours of a rendered Problem. Pairs of a name and its value share one
// of the row colours, so a row reads as a pair.
const (
	cReset  = "\x1b[0m"
	cBold   = "\x1b[1m"
	cRed    = "\x1b[1;31m"
	cYellow = "\x1b[1;33m"
	cGreen  = "\x1b[1;32m"
	cBlue   = "\x1b[1;34m"
)

var rowColours = []string{"\x1b[36m", "\x1b[35m", "\x1b[33m", "\x1b[32m", "\x1b[34m", "\x1b[96m", "\x1b[95m", "\x1b[93m"}

type painter bool

func (on painter) paint(colour, s string) string {
	if !on || s == "" {
		return s
	}
	return colour + s + cReset
}

// Render writes Problems the way they are shown in a terminal: the message,
// the place with the source line and a marker, and the Help with its fix.
// Without colour the layout alone carries the meaning.
func Render(ps []*Problem, colour bool) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.render(painter(colour))
	}
	return strings.Join(out, "\n\n")
}

func (p *Problem) render(c painter) string {
	var b strings.Builder
	sev := cRed
	if p.Severity == Warning {
		sev = cYellow
	}
	if p.Output != "" {
		b.WriteString(p.Output + "\n")
	}
	b.WriteString(c.paint(sev, p.Severity.String()) + c.paint(cBold, ": "+p.Message) + "\n")

	num := ""
	if p.Line > 0 {
		num = strconv.Itoa(p.Line)
	}
	width := max(2, len(num))
	pad := strings.Repeat(" ", width)
	bar := c.paint(cBlue, pad+" |")
	numbered := c.paint(cBlue, fmt.Sprintf("%*s |", width, num))

	if p.File != "" {
		where := p.File
		if p.Line > 0 {
			where += fmt.Sprintf(":%d:%d", p.Line, p.Col)
		}
		b.WriteString(pad + c.paint(cBlue, "-->") + " " + where + "\n")
	}
	if p.Line > 0 {
		b.WriteString(bar + "\n")
		b.WriteString(numbered + " " + p.Source + "\n")
		marker := strings.Repeat("^", max(1, p.Len))
		if p.Label != "" {
			marker += " " + p.Label
		}
		b.WriteString(bar + " " + strings.Repeat(" ", max(0, p.Col-1)) + c.paint(sev, marker) + "\n")
		b.WriteString(bar + "\n")
	}

	b.WriteString(c.paint(cGreen, "help") + ": " + p.Help)
	rowColour := map[string]string{}
	if len(p.Rows) > 0 {
		wide := 0
		for _, r := range p.Rows {
			wide = max(wide, utf8.RuneCountInString(r.Name))
		}
		for i, r := range p.Rows {
			col := rowColours[i%len(rowColours)]
			rowColour[r.Name] = col
			gap := strings.Repeat(" ", wide-utf8.RuneCountInString(r.Name)+2)
			b.WriteString("\n" + bar + "   " + c.paint(col, r.Name) + gap + c.paint(col, r.Value))
		}
	}
	switch {
	case p.HasReplace && p.Line > 0:
		src := []rune(p.Source)
		from := min(max(0, p.Col-1), len(src))
		to := min(from+p.Len, len(src))
		col := cGreen
		if rc, ok := rowColour[p.Replace]; ok {
			col = rc
		}
		b.WriteString("\n" + bar + "\n" + numbered + " " + string(src[:from]) + c.paint(col, p.Replace) + string(src[to:]))
	case p.Example != "":
		b.WriteString("\n" + bar)
		for _, line := range strings.Split(p.Example, "\n") {
			if line == "" {
				b.WriteString("\n" + bar)
				continue
			}
			b.WriteString("\n" + bar + "   " + c.paint(cGreen, line))
		}
	}
	return b.String()
}

// Tally is the closing line of a run that found Problems: "2 errors, 1 warning".
func Tally(ps []*Problem) string {
	e, w := Problems(ps).Count()
	var parts []string
	if e > 0 {
		parts = append(parts, plural(e, "error"))
	}
	if w > 0 {
		parts = append(parts, plural(w, "warning"))
	}
	return strings.Join(parts, ", ")
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}
