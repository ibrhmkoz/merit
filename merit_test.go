package merit_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/ibrhmkoz/merit"
	"github.com/ibrhmkoz/merit/internal/assert"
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
	assert.Prints(t, speed, `
		0.5000 [#####.....] Speed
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

	// Huge finite weights normalize without overflowing to +Inf.
	hugeA := merit.Leaf("A", 0.10)
	hugeB := merit.Leaf("B", 0.10)
	hugeHarm := merit.WeightedHarmonic("HugeH", merit.Weight(hugeA, 1e308), merit.Weight(hugeB, 1e308))
	if math.Abs(hugeHarm.Score()-0.10) > 1e-12 {
		t.Errorf("WeightedHarmonic huge weights = %.6f, want 0.10", hugeHarm.Score())
	}
	hugeGeom := merit.WeightedGeometric("HugeG", merit.Weight(hugeA, 1e308), merit.Weight(hugeB, 1e308))
	if math.Abs(hugeGeom.Score()-0.10) > 1e-12 {
		t.Errorf("WeightedGeometric huge weights = %.6f, want 0.10", hugeGeom.Score())
	}
	assert.Prints(t, hugeHarm, `
		0.1000 [#.........] HugeH (harmonic)
		0.1000 [#.........] +- 50% A
		0.1000 [#.........] \- 50% B
	`)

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
	assert.Prints(t, service, `
		0.7849 [########..] Service (geometric)
		0.8471 [########..] +- 60% Diagnosis (harmonic)
		0.9000 [#########.] |  +- Detection
		0.8000 [########..] |  \- Fidelity
		0.7000 [#######...] \- 40% Availability (min)
		0.9500 [#########.]    +- Primary
		0.7000 [#######...]    \- Replica
	`)
	assert.Prints(t, service.At("Diagnosis"), `
		0.8471 [########..] Diagnosis (harmonic)
		0.9000 [#########.] +- Detection
		0.8000 [########..] \- Fidelity
	`)
	assert.Prints(t, service.At("Replica"), `
		0.7000 [#######...] Replica
	`)

	// Exact 0 and 1 keep distinct bars; interior values clamp to 1..9 cells.
	boundaries := merit.Geometric(
		"Boundaries",
		merit.Leaf("Floor", 0.04),
		merit.Leaf("NearIdeal", 0.96),
		merit.Leaf("Ideal", 1.00),
	)
	assert.Prints(t, boundaries, `
		0.3374 [###.......] Boundaries (geometric)
		0.0400 [#.........] +- Floor
		0.9600 [#########.] +- NearIdeal
		1.0000 [##########] \- Ideal
	`)

	// Bar reflects the unrounded score, so tiny positive floors stay distinct from exact 0/1.
	nearExtremes := merit.Min(
		"Extremes",
		merit.Leaf("AlmostZero", 0.00004),
		merit.Leaf("AlmostOne", 0.99996),
	)
	assert.Prints(t, nearExtremes, `
		0.0000 [#.........] Extremes (min)
		0.0000 [#.........] +- AlmostZero
		1.0000 [#########.] \- AlmostOne
	`)

	// Dropped weights omit percentages; tiny active weights show <1%.
	rollout := merit.WeightedHarmonic(
		"Rollout",
		merit.Weight(merit.Leaf("Rigor", 0.90), 400),
		merit.Weight(merit.Leaf("Speed", 0.50), 100),
		merit.Weight(merit.Leaf("Tiny", 0.80), 1),
		merit.Weight(merit.Leaf("Canary", 0.00), 0),
	)
	assert.Prints(t, rollout, `
		0.7759 [########..] Rollout (harmonic)
		0.9000 [#########.] +- 80% Rigor
		0.5000 [#####.....] +- 20% Speed
		0.8000 [########..] +- <1% Tiny
		0.0000 [..........] \- Canary (dropped)
	`)

	// All-dropped weights score 0 and mark every child dropped.
	allDropped := merit.WeightedGeometric(
		"AllDropped",
		merit.Weight(merit.Leaf("A", 0.90), 0),
		merit.Weight(merit.Leaf("B", 0.80), math.NaN()),
		merit.Weight(merit.Leaf("C", 0.70), math.Inf(1)),
	)
	assert.Prints(t, allDropped, `
		0.0000 [..........] AllDropped (geometric)
		0.9000 [#########.] +- A (dropped)
		0.8000 [########..] +- B (dropped)
		0.7000 [#######...] \- C (dropped)
	`)

	// Three-level nesting exercises both "|  " and "   " continuation prefixes.
	deep := merit.Geometric(
		"Root",
		merit.Min(
			"BranchA",
			merit.Harmonic("SubA", merit.Leaf("L1", 0.90), merit.Leaf("L2", 0.80)),
			merit.Leaf("L3", 0.70),
		),
		merit.Min("BranchB", merit.Leaf("L4", 0.60)),
	)
	assert.Prints(t, deep, `
		0.6481 [######....] Root (geometric)
		0.7000 [#######...] +- BranchA (min)
		0.8471 [########..] |  +- SubA (harmonic)
		0.9000 [#########.] |  |  +- L1
		0.8000 [########..] |  |  \- L2
		0.7000 [#######...] |  \- L3
		0.6000 [######....] \- BranchB (min)
		0.6000 [######....]    \- L4
	`)

	// Weighted zero Node child and unnamed leaf format without trailing spaces.
	weightedZero := merit.WeightedGeometric(
		"WeightedZero",
		merit.Weight(merit.Node{}, 1),
		merit.Weight(merit.Leaf("Present", 0.80), 1),
	)
	assert.Prints(t, weightedZero, `
		0.0000 [..........] WeightedZero (geometric)
		0.0000 [..........] +- 50% <zero>
		0.8000 [########..] \- 50% Present
	`)
	if got := merit.Leaf("", 0.5).String(); got != "0.5000 [#####.....]\n" {
		t.Errorf("unnamed leaf String() = %q, want %q", got, "0.5000 [#####.....]\n")
	}

	// A zero Node child stays visible as <zero> and does not match At("").
	withZero := merit.Min("Partial", merit.Node{}, merit.Leaf("Present", 0.80))
	if withZero.At("").Name() != "" || withZero.At("").Score() != 0 {
		t.Fatalf(`At("") must not match <zero> child`)
	}
	assert.Prints(t, withZero, `
		0.0000 [..........] Partial (min)
		0.0000 [..........] +- <zero>
		0.8000 [########..] \- Present
	`)

	assert.Prints(t, merit.Min("Empty"), `
		0.0000 [..........] Empty (min)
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

