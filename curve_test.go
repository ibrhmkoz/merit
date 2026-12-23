package merit_test

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ibrhmkoz/merit"
	"github.com/ibrhmkoz/merit/internal/assert"
)

func TestCurve(t *testing.T) {
	var zeroPlot merit.Plot
	if zeroPlot.String() != "" {
		t.Fatalf("zero Plot must format empty, got %q", zeroPlot.String())
	}

	called := false
	probe := func(x float64) merit.Node {
		called = true
		return merit.Leaf("Probe", x)
	}
	for _, bad := range []struct {
		fn       func(float64) merit.Node
		from, to float64
	}{
		{nil, 0, 1},
		{probe, math.NaN(), 1},
		{probe, 0, math.NaN()},
		{probe, math.Inf(-1), 1},
		{probe, 0, math.Inf(1)},
	} {
		if got := merit.Curve(bad.fn, bad.from, bad.to).String(); got != "" {
			t.Fatalf("invalid Curve(%v, %v) must format empty, got %q", bad.from, bad.to, got)
		}
	}
	if called {
		t.Fatal("Curve with non-finite bounds must not invoke fn")
	}

	// Smooth exponential decay with a red-line boundary at 0.05.
	httpErrors := func(rate float64) merit.Node {
		if rate < 0 || rate > 0.05 {
			return merit.Leaf("HTTP5xx", 0)
		}
		return merit.Leaf("HTTP5xx", math.Exp(-rate/0.02))
	}
	assert.Prints(t, merit.Curve(httpErrors, 0, 0.07), `
		     ┌────────────────────────────────┐ HTTP5xx
		1.00 ┤█▄                              │
		     │███▅▁                           │
		0.50 ┤█████▇▄▂                        │
		     │█████████▆▅▄▂▁                  │
		0.00 ┤███████████████▇▇▆▅▅▄▄▃         │
		     └────────────────────────────────┘
		      0           0.035           0.07
	`)

	// Harsh cliff at 1000ms (drops from 0.50 straight to 0) vs smooth landing at 1000ms.
	latencyCliff := func(ms float64) merit.Node {
		if ms > 1000 {
			return merit.Leaf("Latency", 0)
		}
		return merit.Leaf("Latency", 1-ms/2000)
	}
	assert.Prints(t, merit.Curve(latencyCliff, 0, 1200), `
		     ┌────────────────────────────────┐ Latency
		1.00 ┤█▇▆▆▅▄▃▃▂▁                      │
		     │███████████▇▇▆▅▄▄▃▂▁▁           │
		0.50 ┤██████████████████████▇▆▅▅      │
		     │██████████████████████████      │
		0.00 ┤██████████████████████████      │
		     └────────────────────────────────┘
		      0            600            1200
	`)

	latencySmooth := func(ms float64) merit.Node {
		if ms > 1000 {
			return merit.Leaf("Latency", 0)
		}
		if ms <= 100 {
			return merit.Leaf("Latency", 1)
		}
		u := (ms - 100) / 900
		return merit.Leaf("Latency", (1-u*u)*(1-u*u))
	}
	assert.Prints(t, merit.Curve(latencySmooth, 0, 1200), `
		     ┌────────────────────────────────┐ Latency
		1.00 ┤███▇▇▇▆▅▄▂                      │
		     │███████████▆▄▂                  │
		0.50 ┤██████████████▇▄▂               │
		     │█████████████████▇▅▂            │
		0.00 ┤█████████████████████▆▄▂▁▁      │
		     └────────────────────────────────┘
		      0            600            1200
	`)

	// Soft floor (0.01) renders a 1/8th carpet (▁), distinct from exact red-line 0.00 (empty air).
	floorThenCliff := func(x float64) merit.Node {
		if x > 0.75 {
			return merit.Leaf("FloorCliff", 0)
		}
		return merit.Leaf("FloorCliff", max(0.01, math.Exp(-x/0.12)))
	}
	assert.Prints(t, merit.Curve(floorThenCliff, 0, 1), `
		     ┌────────────────────────────────┐ FloorCliff
		1.00 ┤█                               │
		     │█▇                              │
		0.50 ┤██▇▂                            │
		     │████▆▂                          │
		0.00 ┤███████▆▅▄▃▂▂▁▁▁▁▁▁▁▁▁▁▁        │
		     └────────────────────────────────┘
		      0             0.5              1
	`)

	// Non-zero lower bound [200, 1000] interpolates linearly across the shifted window.
	assert.Prints(t, merit.Curve(latencyCliff, 200, 1000), `
		     ┌────────────────────────────────┐ Latency
		1.00 ┤▄▃▃▂▂▁▁                         │
		     │█████████▇▇▆▆▅▅▄▄▃▃▂▂▁▁         │
		0.50 ┤█████████████████████████▇▇▆▆▅▅▄│
		     │████████████████████████████████│
		0.00 ┤████████████████████████████████│
		     └────────────────────────────────┘
		      200           600           1000
	`)

	// Reversed bounds normalize to ascending left-to-right [from, to].
	if merit.Curve(latencySmooth, 1200, 0).String() != merit.Curve(latencySmooth, 0, 1200).String() {
		t.Fatal("reversed Curve(1200, 0) must normalize identically to Curve(0, 1200)")
	}
}

func TestCurveEdgeCases(t *testing.T) {
	// First non-empty name wins even when early samples return zero Node and later samples change names.
	// Near-ideal 0.999 renders ▇ (39/40 eighths) on the top row, distinct from exact 1.00 (█).
	multiName := func(x float64) merit.Node {
		switch {
		case x < 0.25:
			return merit.Node{}
		case x < 0.60:
			return merit.Leaf("FirstName", 0.999)
		default:
			return merit.Leaf("LaterName", 1.0)
		}
	}
	assert.Prints(t, merit.Curve(multiName, 0, 1), `
		     ┌────────────────────────────────┐ FirstName
		1.00 ┤        ▇▇▇▇▇▇▇▇▇▇▇█████████████│
		     │        ████████████████████████│
		0.50 ┤        ████████████████████████│
		     │        ████████████████████████│
		0.00 ┤        ████████████████████████│
		     └────────────────────────────────┘
		      0             0.5              1
	`)

	// Degenerate single-point interval with -0.0 prints one clean "0" tick and exact 0.50 (▄ on middle row).
	assert.Prints(t, merit.Curve(func(float64) merit.Node {
		return merit.Leaf("Point", 0.50)
	}, math.Copysign(0, -1), 0), `
		     ┌────────────────────────────────┐ Point
		1.00 ┤                                │
		     │                                │
		0.50 ┤▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄│
		     │████████████████████████████████│
		0.00 ┤████████████████████████████████│
		     └────────────────────────────────┘
		      0
	`)

	// Long scientific-notation bounds omit the midpoint tick when three labels would crowd 32 columns.
	assert.Prints(t, merit.Curve(func(float64) merit.Node {
		return merit.Leaf("Subnormal", 1.0)
	}, -1.23456e-100, -1.23455e-100), `
		     ┌────────────────────────────────┐ Subnormal
		1.00 ┤████████████████████████████████│
		     │████████████████████████████████│
		0.50 ┤████████████████████████████████│
		     │████████████████████████████████│
		0.00 ┤████████████████████████████████│
		     └────────────────────────────────┘
		      -1.23456e-100      -1.23455e-100
	`)

	// Unnamed leaf omits header space; huge ±1e308 bounds never overflow, emit trailing spaces,
	// or use fallback-prone Braille glyphs (U+2800..U+28FF) that misalign IDE box borders.
	unnamed := merit.Curve(func(x float64) merit.Node {
		if x >= 0 {
			return merit.Leaf("", 1)
		}
		return merit.Leaf("", 0)
	}, -1e308, 1e308).String()
	if unnamed == "" {
		t.Fatal("Curve(-1e308, 1e308) must render non-empty plot without overflow")
	}
	lines := strings.Split(strings.TrimSuffix(unnamed, "\n"), "\n")
	wantWidth := utf8.RuneCountInString(lines[0])
	for i, line := range lines {
		if strings.HasSuffix(line, " ") || strings.HasSuffix(line, "\t") {
			t.Fatalf("trailing whitespace on Curve line %q", line)
		}
		if i < len(lines)-1 && utf8.RuneCountInString(line) != wantWidth {
			t.Fatalf("box row %d rune width = %d, want %d: %q", i, utf8.RuneCountInString(line), wantWidth, line)
		}
		for _, r := range line {
			if r >= 0x2800 && r <= 0x28FF {
				t.Fatalf("Curve output must not use fallback-prone Braille rune %U", r)
			}
		}
	}
}
