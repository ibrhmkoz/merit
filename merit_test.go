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
	if !zero.IsZero() || zero.Score() != 0 || zero.Name() != "" || zero.String() != "" || !zero.At("Speed").IsZero() {
		t.Fatalf("zero Node must return empty values, got isZero=%v score=%v name=%q str=%q", zero.IsZero(), zero.Score(), zero.Name(), zero.String())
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
		leaf := merit.Leaf("Speed", tc.raw)
		if leaf.IsZero() || leaf.Score() != tc.want || math.Signbit(leaf.Score()) {
			t.Errorf("Leaf(%v): isZero=%v score=%v (signbit=%v), want %v", tc.raw, leaf.IsZero(), leaf.Score(), math.Signbit(leaf.Score()), tc.want)
		}
	}

	speed := merit.Leaf("Speed", 0.5)
	if speed.Name() != "Speed" || speed.At(speed.Name()).Score() != 0.5 || !speed.At("Missing").IsZero() {
		t.Fatalf("unexpected leaf lookup on %v", speed)
	}
	assert.Prints(t, speed, `
		0.5000 ▕█████     ▏ Speed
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

	// Tiny positive scores must not overflow reciprocals in Harmonic.
	tinyA := merit.Leaf("TinyA", 1e-310)
	tinyB := merit.Leaf("TinyB", 1e-310)
	tinyC := merit.Leaf("TinyC", 2e-310)
	if got := merit.Harmonic("TinySame", tinyA, tinyB).Score(); got != 1e-310 {
		t.Errorf("Harmonic(1e-310, 1e-310) = %g, want 1e-310", got)
	}
	tinyMin := merit.Min("TinyMin", tinyA, tinyC).Score()
	tinyHarm := merit.Harmonic("TinyHarm", tinyA, tinyC).Score()
	tinyGeom := merit.Geometric("TinyGeom", tinyA, tinyC).Score()
	if !(tinyMin > 0 && tinyMin <= tinyHarm && tinyHarm <= tinyGeom) {
		t.Errorf("tiny ordering broken: min=%g harm=%g geom=%g", tinyMin, tinyHarm, tinyGeom)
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
	if hugeHarm.Score() != 0.10 {
		t.Errorf("WeightedHarmonic huge weights = %.16f, want 0.10", hugeHarm.Score())
	}
	hugeGeom := merit.WeightedGeometric("HugeG", merit.Weight(hugeA, 1e308), merit.Weight(hugeB, 1e308))
	if hugeGeom.Score() != 0.10 {
		t.Errorf("WeightedGeometric huge weights = %.16f, want 0.10", hugeGeom.Score())
	}
	assert.Prints(t, hugeHarm, `
		0.1000 ▕█         ▏ HugeH (harmonic)
		0.1000 ▕█         ▏ ├─ 50% A
		0.1000 ▕█         ▏ └─ 50% B
	`)

	// All-1.0 children stay exact 1.0 with a full 10-cell bar across tricky denominators.
	allOneWeighted := merit.WeightedHarmonic(
		"Rollout",
		merit.Weight(merit.Leaf("API", 1), 2),
		merit.Weight(merit.Leaf("DB", 1), 3),
		merit.Weight(merit.Leaf("Cache", 1), 1),
	)
	if allOneWeighted.Score() != 1 {
		t.Errorf("WeightedHarmonic(1, 1, 1) with 2:3:1 = %.17f, want exact 1", allOneWeighted.Score())
	}
	assert.Prints(t, allOneWeighted, `
		1.0000 ▕██████████▏ Rollout (harmonic)
		1.0000 ▕██████████▏ ├─ 33% API
		1.0000 ▕██████████▏ ├─ 50% DB
		1.0000 ▕██████████▏ └─ 17% Cache
	`)

	nineOnes := make([]merit.Node, 9)
	for i := range nineOnes {
		nineOnes[i] = merit.Leaf("L", 1)
	}
	if got := merit.Harmonic("Nine", nineOnes...).Score(); got != 1 {
		t.Errorf("Harmonic on 9 ones = %.17f, want exact 1", got)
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
	assert.Prints(t, service, `
		0.7849 ▕███████▉  ▏ Service (geometric)
		0.8471 ▕████████▌ ▏ ├─ 60% Diagnosis (harmonic)
		0.9000 ▕█████████ ▏ │  ├─ Detection
		0.8000 ▕████████  ▏ │  └─ Fidelity
		0.7000 ▕███████   ▏ └─ 40% Availability (min)
		0.9500 ▕█████████▌▏    ├─ Primary
		0.7000 ▕███████   ▏    └─ Replica
	`)
	assert.Prints(t, service.At("Diagnosis"), `
		0.8471 ▕████████▌ ▏ Diagnosis (harmonic)
		0.9000 ▕█████████ ▏ ├─ Detection
		0.8000 ▕████████  ▏ └─ Fidelity
	`)
	assert.Prints(t, service.At("Replica"), `
		0.7000 ▕███████   ▏ Replica
	`)

	// Sub-cell eighth-blocks separate every 1/8th step within a single character cell.
	eighths := merit.Min(
		"Eighths",
		merit.Leaf("E1", 1.0/80.0),
		merit.Leaf("E2", 2.0/80.0),
		merit.Leaf("E3", 3.0/80.0),
		merit.Leaf("E4", 4.0/80.0),
		merit.Leaf("E5", 5.0/80.0),
		merit.Leaf("E6", 6.0/80.0),
		merit.Leaf("E7", 7.0/80.0),
		merit.Leaf("E8", 8.0/80.0),
	)
	assert.Prints(t, eighths, `
		0.0125 ▕▏         ▏ Eighths (min)
		0.0125 ▕▏         ▏ ├─ E1
		0.0250 ▕▎         ▏ ├─ E2
		0.0375 ▕▍         ▏ ├─ E3
		0.0500 ▕▌         ▏ ├─ E4
		0.0625 ▕▋         ▏ ├─ E5
		0.0750 ▕▊         ▏ ├─ E6
		0.0875 ▕▉         ▏ ├─ E7
		0.1000 ▕█         ▏ └─ E8
	`)

	// Exact 0 and 1 keep distinct bars; interior values clamp to 1..79 eighths.
	boundaries := merit.Geometric(
		"Boundaries",
		merit.Leaf("Floor", 0.04),
		merit.Leaf("NearIdeal", 0.96),
		merit.Leaf("Ideal", 1.00),
	)
	assert.Prints(t, boundaries, `
		0.3374 ▕███▍      ▏ Boundaries (geometric)
		0.0400 ▕▍         ▏ ├─ Floor
		0.9600 ▕█████████▋▏ ├─ NearIdeal
		1.0000 ▕██████████▏ └─ Ideal
	`)

	// Bar reflects the unrounded score, so tiny positive floors stay distinct from exact 0/1.
	nearExtremes := merit.Min(
		"Extremes",
		merit.Leaf("AlmostZero", 0.00004),
		merit.Leaf("AlmostOne", 0.99996),
	)
	assert.Prints(t, nearExtremes, `
		0.0000 ▕▏         ▏ Extremes (min)
		0.0000 ▕▏         ▏ ├─ AlmostZero
		1.0000 ▕█████████▉▏ └─ AlmostOne
	`)

	// Dropped weights mute the gutter so inactive zero leaves never look like red-line alarms.
	rollout := merit.WeightedHarmonic(
		"Rollout",
		merit.Weight(merit.Leaf("Rigor", 0.90), 400),
		merit.Weight(merit.Leaf("Speed", 0.50), 100),
		merit.Weight(merit.Leaf("Tiny", 0.80), 1),
		merit.Weight(merit.Leaf("Canary", 0.00), 0),
	)
	assert.Prints(t, rollout, `
		0.7759 ▕███████▊  ▏ Rollout (harmonic)
		0.9000 ▕█████████ ▏ ├─ 80% Rigor
		0.5000 ▕█████     ▏ ├─ 20% Speed
		0.8000 ▕████████  ▏ ├─ <1% Tiny
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ └─ Canary (dropped)
	`)

	// Descendants of a dropped branch and dropped zero Nodes also mute their gutters.
	canaryGroup := merit.Harmonic("CanaryGroup", merit.Leaf("CanaryAPI", 0.90), merit.Leaf("CanaryDB", 0.00))
	droppedSubtree := merit.WeightedGeometric(
		"Prod",
		merit.Weight(merit.Leaf("Live", 0.95), 1),
		merit.Weight(canaryGroup, 0),
		merit.Weight(merit.Node{}, 0),
	)
	assert.Prints(t, droppedSubtree, `
		0.9500 ▕█████████▌▏ Prod (geometric)
		0.9500 ▕█████████▌▏ ├─ 100% Live
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ ├─ CanaryGroup (harmonic) (dropped)
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ │  ├─ CanaryAPI
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ │  └─ CanaryDB
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ └─ <zero> (dropped)
	`)
	// Inspecting canaryGroup directly still formats its own evaluated subtree as active.
	assert.Prints(t, canaryGroup, `
		0.0000 ▕          ▏ CanaryGroup (harmonic)
		0.9000 ▕█████████ ▏ ├─ CanaryAPI
		0.0000 ▕          ▏ └─ CanaryDB
	`)

	halfPercent := merit.WeightedGeometric(
		"HalfPercent",
		merit.Weight(merit.Leaf("Healthy", 0.90), 199),
		merit.Weight(merit.Leaf("Fatal", 0.00), 1),
	)
	assert.Prints(t, halfPercent, `
		0.0000 ▕          ▏ HalfPercent (geometric)
		0.9000 ▕█████████ ▏ ├─ 99% Healthy
		0.0000 ▕          ▏ └─  1% Fatal
	`)

	// At skips dropped branches so active siblings with the same key win, and dropped-only keys return zero.
	withDropped := merit.WeightedGeometric(
		"Mixed",
		merit.Weight(merit.Leaf("Latency", 0.10), 0),
		merit.Weight(merit.Leaf("Latency", 0.90), 1),
		merit.Weight(merit.Leaf("Disabled", 0.50), 0),
	)
	if got := withDropped.At("Latency"); got.IsZero() || got.Score() != 0.90 {
		t.Fatalf("At(Latency) = (isZero=%v score=%v), want active 0.90", got.IsZero(), got.Score())
	}
	if !withDropped.At("Disabled").IsZero() {
		t.Fatalf("At(Disabled) must return zero Node for dropped branch")
	}

	// All-dropped weights score 0 and mark every child dropped.
	allDropped := merit.WeightedGeometric(
		"AllDropped",
		merit.Weight(merit.Leaf("A", 0.90), 0),
		merit.Weight(merit.Leaf("B", 0.80), math.NaN()),
		merit.Weight(merit.Leaf("C", 0.70), math.Inf(1)),
	)
	assert.Prints(t, allDropped, `
		0.0000 ▕          ▏ AllDropped (geometric)
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ ├─ A (dropped)
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ ├─ B (dropped)
		  --   ▕╌╌╌╌╌╌╌╌╌╌▏ └─ C (dropped)
	`)

	// Three-level nesting exercises both "│  " and "   " continuation prefixes.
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
		0.6481 ▕██████▌   ▏ Root (geometric)
		0.7000 ▕███████   ▏ ├─ BranchA (min)
		0.8471 ▕████████▌ ▏ │  ├─ SubA (harmonic)
		0.9000 ▕█████████ ▏ │  │  ├─ L1
		0.8000 ▕████████  ▏ │  │  └─ L2
		0.7000 ▕███████   ▏ │  └─ L3
		0.6000 ▕██████    ▏ └─ BranchB (min)
		0.6000 ▕██████    ▏    └─ L4
	`)

	// Weighted zero Node child, unnamed leaf, and unnamed branch format cleanly without extra spaces.
	weightedZero := merit.WeightedGeometric(
		"WeightedZero",
		merit.Weight(merit.Node{}, 1),
		merit.Weight(merit.Leaf("Present", 0.80), 1),
	)
	assert.Prints(t, weightedZero, `
		0.0000 ▕          ▏ WeightedZero (geometric)
		0.0000 ▕          ▏ ├─ 50% <zero>
		0.8000 ▕████████  ▏ └─ 50% Present
	`)
	assert.Prints(t, merit.Leaf("", 0.5), `
		0.5000 ▕█████     ▏
	`)
	assert.Prints(t, merit.Min("", merit.Leaf("API", 0.5)), `
		0.5000 ▕█████     ▏ (min)
		0.5000 ▕█████     ▏ └─ API
	`)

	// A zero Node child stays visible as <zero> and is skipped by At("") in favor of a real unnamed leaf.
	withZero := merit.Min("Partial", merit.Node{}, merit.Leaf("", 0.80))
	if found := withZero.At(""); found.IsZero() || found.Score() != 0.80 {
		t.Fatalf(`At("") = (isZero=%v score=%v), want real unnamed leaf 0.80`, found.IsZero(), found.Score())
	}
	assert.Prints(t, withZero, `
		0.0000 ▕          ▏ Partial (min)
		0.0000 ▕          ▏ ├─ <zero>
		0.8000 ▕████████  ▏ └─
	`)

	assert.Prints(t, merit.Min("Empty"), `
		0.0000 ▕          ▏ Empty (min)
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
		minScore := merit.Min("N", a, b, c).Score()
		harmScore := merit.Harmonic("N", a, b, c).Score()
		geomScore := merit.Geometric("N", a, b, c).Score()
		for i, got := range []float64{minScore, harmScore, geomScore} {
			if math.IsNaN(got) || got < 0 || got > 1 {
				t.Fatalf("trial %d op %d out of [0, 1]: %v", trial, i, got)
			}
		}
		if minScore > harmScore || harmScore > geomScore+1e-12 {
			t.Fatalf("trial %d ordering broken: min=%.15f harm=%.15f geom=%.15f", trial, minScore, harmScore, geomScore)
		}

		// Weighted ordering preserves Min <= WeightedHarmonic <= WeightedGeometric.
		wa := merit.Weight(a, w1)
		wb := merit.Weight(b, w2)
		wc := merit.Weight(c, w3)
		wHarm := merit.WeightedHarmonic("N", wa, wb, wc).Score()
		wGeom := merit.WeightedGeometric("N", wa, wb, wc).Score()
		if minScore > wHarm || wHarm > wGeom+1e-12 {
			t.Fatalf("trial %d weighted ordering broken: min=%.15f harm=%.15f geom=%.15f", trial, minScore, wHarm, wGeom)
		}

		// Permutation invariance: reordering children preserves the score.
		if math.Abs(merit.Harmonic("N", c, a, b).Score()-harmScore) > 1e-12 {
			t.Fatalf("trial %d Harmonic permutation drift", trial)
		}
		if math.Abs(merit.Geometric("N", c, a, b).Score()-geomScore) > 1e-12 {
			t.Fatalf("trial %d Geometric permutation drift", trial)
		}
		if math.Abs(merit.WeightedHarmonic("N", wc, wa, wb).Score()-wHarm) > 1e-12 {
			t.Fatalf("trial %d WeightedHarmonic permutation drift", trial)
		}
		if math.Abs(merit.WeightedGeometric("N", wc, wa, wb).Score()-wGeom) > 1e-12 {
			t.Fatalf("trial %d WeightedGeometric permutation drift", trial)
		}

		// Monotonicity: raising one child never lowers the parent score.
		aUp := merit.Leaf("A", min(1, x+0.05))
		waUp := merit.Weight(aUp, w1)
		if merit.Min("N", aUp, b, c).Score() < minScore {
			t.Fatalf("trial %d Min violated monotonicity", trial)
		}
		if merit.Harmonic("N", aUp, b, c).Score() < harmScore-1e-12 {
			t.Fatalf("trial %d Harmonic violated monotonicity", trial)
		}
		if merit.Geometric("N", aUp, b, c).Score() < geomScore-1e-12 {
			t.Fatalf("trial %d Geometric violated monotonicity", trial)
		}
		if merit.WeightedHarmonic("N", waUp, wb, wc).Score() < wHarm-1e-12 {
			t.Fatalf("trial %d WeightedHarmonic violated monotonicity", trial)
		}
		if merit.WeightedGeometric("N", waUp, wb, wc).Score() < wGeom-1e-12 {
			t.Fatalf("trial %d WeightedGeometric violated monotonicity", trial)
		}

		// Exact idempotency: every combinator preserves f(x, x, x) == x without drift.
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
			if got != x {
				t.Fatalf("trial %d idempotency broken at %d: got %.17f, want %.17f", trial, i, got, x)
			}
		}
	}
}
