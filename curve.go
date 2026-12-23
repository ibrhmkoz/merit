package merit

import (
	"math"
	"strconv"
	"strings"
)

const (
	plotCols    = 32
	plotRows    = 5
	plotEighths = plotRows * 8
)

var verticalBlocks = [9]rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// Plot is a sampled 40-step block desirability curve over a finite input interval.
// The zero value formats as "".
type Plot struct {
	_       [0]func()
	name    string
	from    float64
	to      float64
	heights [plotCols]uint8
	valid   bool
}

// Curve samples fn across [from, to] into a [0, 1] block desirability plot.
// Reversed bounds normalize to ascending [min, max]. Nil functions or non-finite bounds
// return the zero Plot.
func Curve(fn func(float64) Node, from, to float64) Plot {
	if fn == nil || math.IsNaN(from) || math.IsNaN(to) || math.IsInf(from, 0) || math.IsInf(to, 0) {
		return Plot{}
	}
	if from > to { //alel:ignore equivalent: swapping equal bounds preserves the interval
		from, to = to, from
	}

	p := Plot{from: from, to: to, valid: true}
	for col := range plotCols {
		// Convex combination avoids overflow on wide intervals like [-1e308, 1e308].
		t := float64(col) / float64(plotCols-1)
		x := from*(1-t) + to*t
		node := fn(x)
		if p.name == "" {
			p.name = node.Name()
		}
		p.heights[col] = scoreToEighths(node.Score())
	}
	return p
}

// String formats the [0, 1] desirability curve using native monospace eighth-blocks
// with Y-axis ticks, X-axis bounds, and node name, or "" for the zero Plot.
func (p Plot) String() string {
	if !p.valid {
		return ""
	}
	var out strings.Builder
	border := strings.Repeat("─", plotCols)
	out.WriteString("     ┌")
	out.WriteString(border)
	out.WriteRune('┐')
	writeTokens(&out, p.name)
	out.WriteByte('\n')

	for r := range plotRows {
		switch r {
		case 0:
			out.WriteString("1.00 ┤")
		case plotRows / 2:
			out.WriteString("0.50 ┤")
		case plotRows - 1:
			out.WriteString("0.00 ┤")
		default:
			out.WriteString("     │")
		}
		rowBottom := (plotRows - 1 - r) * 8
		for col := range plotCols {
			fill := max(0, min(8, int(p.heights[col])-rowBottom))
			out.WriteRune(verticalBlocks[fill])
		}
		out.WriteString("│\n")
	}

	out.WriteString("     └")
	out.WriteString(border)
	out.WriteString("┘\n")

	s0 := formatAxisValue(p.from)
	if p.from == p.to {
		out.WriteString("      ")
		out.WriteString(s0)
		out.WriteByte('\n')
		return out.String()
	}

	sm := formatAxisValue(0.5*p.from + 0.5*p.to)
	s1 := formatAxisValue(p.to)
	if len(s0)+len(sm)+len(s1)+2 <= plotCols {
		rem := plotCols - len(s0) - len(sm) - len(s1)
		padLeft := rem / 2
		padRight := rem - padLeft
		out.WriteString("      ")
		out.WriteString(s0)
		out.WriteString(strings.Repeat(" ", padLeft))
		out.WriteString(sm)
		out.WriteString(strings.Repeat(" ", padRight))
		out.WriteString(s1)
		out.WriteByte('\n')
		return out.String()
	}

	pad := plotCols - len(s0) - len(s1)
	out.WriteString("      ")
	out.WriteString(s0)
	out.WriteString(strings.Repeat(" ", pad))
	out.WriteString(s1)
	out.WriteByte('\n')
	return out.String()
}

func scoreToEighths(score float64) uint8 {
	// Reserve 0 and 40 eighths for exact 0 and 1 so soft floors stay distinct from red-line cliffs.
	switch {
	case score <= 0:
		return 0
	case score >= 1:
		return plotEighths
	default:
		return uint8(max(1, min(plotEighths-1, int(math.Round(score*plotEighths)))))
	}
}

func formatAxisValue(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', 6, 64)
}
