package merit_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/ibrhmkoz/merit"
)

func TestLeafAndZeroValue(t *testing.T) {
	var zero merit.Node
	if zero.Score() != 0 || zero.Name() != "" || zero.String() != "" || zero.At("Speed").Score() != 0 {
		t.Fatalf("zero Node must return empty values, got score=%v name=%q str=%q", zero.Score(), zero.Name(), zero.String())
	}

	const speedKey merit.Key = "Speed"
	if speedKey.String() != "Speed" {
		t.Fatalf("Key.String() = %q, want Speed", speedKey.String())
	}

	cases := []struct {
		raw  float64
		want float64
	}{
		{math.NaN(), 0},
		{math.Inf(-1), 0},
		{-0.25, 0},
		{math.Copysign(0, -1), 0},
		{0, 0},
		{0.625, 0.625},
		{1, 1},
		{1.4, 1},
		{math.Inf(1), 1},
	}
	for _, tc := range cases {
		leaf := merit.Leaf(speedKey, tc.raw)
		if leaf.Score() != tc.want || math.Signbit(leaf.Score()) {
			t.Errorf("Leaf(%v).Score() = %v (signbit=%v), want %v", tc.raw, leaf.Score(), math.Signbit(leaf.Score()), tc.want)
		}
	}

	speed := merit.Leaf(speedKey, 0.5)
	if speed.Name() != "Speed" || speed.At(speedKey).Score() != 0.5 || speed.At("Missing").Score() != 0 {
		t.Fatalf("unexpected leaf lookup on %v", speed)
	}
	assertPrints(t, speed, `
		Speed: 0.5000
	`)
}

func TestCombinators(t *testing.T) {
	high := merit.Leaf("High", 0.90)
	low := merit.Leaf("Low", 0.40)

	minNode := merit.Min("Min", high, low)
	harmNode := merit.Harmonic("Harmonic", high, low)
	geomNode := merit.Geometric("Geometric", high, low)

	if math.Abs(minNode.Score()-0.40) > 1e-12 {
		t.Errorf("Min = %.6f, want 0.40", minNode.Score())
	}
	if math.Abs(harmNode.Score()-2*0.90*0.40/1.30) > 1e-12 {
		t.Errorf("Harmonic = %.6f, want %.6f", harmNode.Score(), 2*0.90*0.40/1.30)
	}
	if math.Abs(geomNode.Score()-0.60) > 1e-12 {
		t.Errorf("Geometric = %.6f, want 0.60", geomNode.Score())
	}

	// Zero is the continuous bottom of [0, 1] across every combinator.
	failed := merit.Leaf("Failed", 0.00)
	if merit.Min("M", high, failed).Score() != 0 {
		t.Error("Min must score 0 when a child is 0")
	}
	if merit.Harmonic("M", high, failed).Score() != 0 {
		t.Error("Harmonic must score 0 when a child is 0")
	}
	if merit.Geometric("M", high, failed).Score() != 0 {
		t.Error("Geometric must score 0 when a child is 0")
	}
	if merit.WeightedHarmonic("M", merit.Weight(high, 4), merit.Weight(failed, 1)).Score() != 0 {
		t.Error("WeightedHarmonic must score 0 when an active child is 0")
	}
	if merit.WeightedGeometric("M", merit.Weight(high, 4), merit.Weight(failed, 1)).Score() != 0 {
		t.Error("WeightedGeometric must score 0 when an active child is 0")
	}

	// Empty inputs score 0.
	if merit.Min("Empty").Score() != 0 {
		t.Error("Min on empty children must score 0")
	}
	if merit.Harmonic("Empty").Score() != 0 {
		t.Error("Harmonic on empty children must score 0")
	}
	if merit.Geometric("Empty").Score() != 0 {
		t.Error("Geometric on empty children must score 0")
	}
	if merit.WeightedHarmonic("Empty").Score() != 0 {
		t.Error("WeightedHarmonic on empty children must score 0")
	}
	if merit.WeightedGeometric("Empty").Score() != 0 {
		t.Error("WeightedGeometric on empty children must score 0")
	}
}

func TestWeightedCombinators(t *testing.T) {
	rigor := merit.Leaf("Rigor", 0.90)
	speed := merit.Leaf("Speed", 0.50)

	// Unnormalized 4:1 must match normalized 0.80:0.20.
	harmA := merit.WeightedHarmonic("M", merit.Weight(rigor, 4), merit.Weight(speed, 1)).Score()
	harmB := merit.WeightedHarmonic("M", merit.Weight(rigor, 0.80), merit.Weight(speed, 0.20)).Score()
	if math.Abs(harmA-harmB) > 1e-12 {
		t.Errorf("WeightedHarmonic normalization mismatch: %.12f vs %.12f", harmA, harmB)
	}
	wantHarm := 1 / (0.80/0.90 + 0.20/0.50)
	if math.Abs(harmA-wantHarm) > 1e-12 {
		t.Errorf("WeightedHarmonic = %.6f, want %.6f", harmA, wantHarm)
	}

	geomA := merit.WeightedGeometric("M", merit.Weight(rigor, 4), merit.Weight(speed, 1)).Score()
	geomB := merit.WeightedGeometric("M", merit.Weight(rigor, 0.80), merit.Weight(speed, 0.20)).Score()
	if math.Abs(geomA-geomB) > 1e-12 {
		t.Errorf("WeightedGeometric normalization mismatch: %.12f vs %.12f", geomA, geomB)
	}
	wantGeom := math.Pow(0.90, 0.80) * math.Pow(0.50, 0.20)
	if math.Abs(geomA-wantGeom) > 1e-12 {
		t.Errorf("WeightedGeometric = %.6f, want %.6f", geomA, wantGeom)
	}

	// Non-positive and non-finite weights drop out cleanly even if their child score is 0.
	dead := merit.Leaf("Dead", 0)
	for _, badWeight := range []float64{0, -2, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := merit.WeightedHarmonic("H", merit.Weight(rigor, 1), merit.Weight(dead, badWeight)).Score(); math.Abs(got-0.90) > 1e-12 {
			t.Errorf("WeightedHarmonic with bad weight %v = %.6f, want 0.90", badWeight, got)
		}
		if got := merit.WeightedGeometric("G", merit.Weight(rigor, 1), merit.Weight(dead, badWeight)).Score(); math.Abs(got-0.90) > 1e-12 {
			t.Errorf("WeightedGeometric with bad weight %v = %.6f, want 0.90", badWeight, got)
		}
	}

	// All-inactive weights score 0.
	if got := merit.WeightedHarmonic("ZeroWeight", merit.Weight(rigor, 0), merit.Weight(speed, -1)).Score(); got != 0 {
		t.Errorf("WeightedHarmonic on inactive weights = %v, want 0", got)
	}
	if got := merit.WeightedGeometric("ZeroWeight", merit.Weight(rigor, 0), merit.Weight(speed, -1)).Score(); got != 0 {
		t.Errorf("WeightedGeometric on inactive weights = %v, want 0", got)
	}
}

func TestTreeLookupAndFormatting(t *testing.T) {
	detection := merit.Leaf("Detection", 0.90)
	fidelity := merit.Leaf("Fidelity", 0.80)
	diagnosis := merit.Harmonic("Diagnosis", detection, fidelity)

	primary := merit.Leaf("Primary", 0.95)
	replica := merit.Leaf("Replica", 0.70)
	availability := merit.Min("Availability", primary, replica)

	service := merit.WeightedGeometric(
		"Service",
		merit.Weight(diagnosis, 0.60),
		merit.Weight(availability, 0.40),
	)
	assertPrints(t, service, `
		Service: 0.7849
		  Diagnosis: 0.8471
		    Detection: 0.9000
		    Fidelity: 0.8000
		  Availability: 0.7000
		    Primary: 0.9500
		    Replica: 0.7000
	`)
	assertPrints(t, service.At("Diagnosis"), `
		Diagnosis: 0.8471
		  Detection: 0.9000
		  Fidelity: 0.8000
	`)
	assertPrints(t, service.At("Replica"), `
		Replica: 0.7000
	`)

	// A zero Node passed as a child contributes 0 without printing an unnamed line.
	withZero := merit.Min("Partial", merit.Node{}, merit.Leaf("Present", 0.80))
	assertPrints(t, withZero, `
		Partial: 0.0000
		  Present: 0.8000
	`)
}

func TestAlgebraicProperties(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 19))

	for trial := range 300 {
		x := rng.Float64()
		y := rng.Float64()
		z := rng.Float64()
		w1 := 0.1 + rng.Float64()*5
		w2 := 0.1 + rng.Float64()*5
		w3 := 0.1 + rng.Float64()*5

		a := merit.Leaf("A", x)
		b := merit.Leaf("B", y)
		c := merit.Leaf("C", z)

		// Equal weights preserve Min <= Harmonic <= Geometric.
		chain := []float64{
			merit.Min("N", a, b, c).Score(),
			merit.Harmonic("N", a, b, c).Score(),
			merit.Geometric("N", a, b, c).Score(),
		}
		for i, got := range chain {
			if math.IsNaN(got) || got < 0 || got > 1 {
				t.Fatalf("trial %d op %d out of [0, 1]: %v", trial, i, got)
			}
			if i > 0 && chain[i-1] > got+1e-12 {
				t.Fatalf("trial %d ordering broken at %d: %.12f > %.12f", trial, i, chain[i-1], got)
			}
		}

		// Weighted ordering preserves Min <= WeightedHarmonic <= WeightedGeometric.
		wa := merit.Weight(a, w1)
		wb := merit.Weight(b, w2)
		wc := merit.Weight(c, w3)
		wChain := []float64{
			merit.Min("N", a, b, c).Score(),
			merit.WeightedHarmonic("N", wa, wb, wc).Score(),
			merit.WeightedGeometric("N", wa, wb, wc).Score(),
		}
		for i, got := range wChain {
			if math.IsNaN(got) || got < 0 || got > 1 {
				t.Fatalf("trial %d weighted op %d out of [0, 1]: %v", trial, i, got)
			}
			if i > 0 && wChain[i-1] > got+1e-12 {
				t.Fatalf("trial %d weighted ordering broken at %d: %.12f > %.12f", trial, i, wChain[i-1], got)
			}
		}

		// Idempotency: every combinator preserves the Harrington scale f(x, x, x) == x.
		u1 := merit.Leaf("S1", x)
		u2 := merit.Leaf("S2", x)
		u3 := merit.Leaf("S3", x)
		same1 := merit.Weight(u1, w1)
		same2 := merit.Weight(u2, w2)
		same3 := merit.Weight(u3, w3)
		for i, got := range []float64{
			merit.Min("N", u1, u2, u3).Score(),
			merit.Harmonic("N", u1, u2, u3).Score(),
			merit.Geometric("N", u1, u2, u3).Score(),
			merit.WeightedHarmonic("N", same1, same2, same3).Score(),
			merit.WeightedGeometric("N", same1, same2, same3).Score(),
		} {
			if math.Abs(got-x) > 1e-11 {
				t.Fatalf("trial %d idempotency broken at %d: got %.12f, want %.12f", trial, i, got, x)
			}
		}
	}
}

func assertPrints(t testing.TB, v fmt.Stringer, want string) {
	t.Helper()
	got := normalizeText(v.String())
	exp := normalizeText(dedentText(want))
	if got != exp {
		t.Errorf("text mismatch:\n--- want ---\n%s\n--- got ---\n%s", exp, got)
	}
}

func normalizeText(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	start, end := 0, len(lines)
	for start < end && lines[start] == "" {
		start++
	}
	for end > start && lines[end-1] == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}

func dedentText(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var prefix string
	found := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		if !found {
			prefix, found = indent, true
			continue
		}
		n := min(len(prefix), len(indent))
		i := 0
		for i < n && prefix[i] == indent[i] {
			i++
		}
		prefix = prefix[:i]
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = ""
			continue
		}
		lines[i] = strings.TrimPrefix(line, prefix)
	}
	return strings.Join(lines, "\n")
}
