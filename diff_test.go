package merit_test

import (
	"strings"
	"testing"

	"github.com/ibrhmkoz/merit"
	"github.com/ibrhmkoz/merit/internal/assert"
)

func TestDiff(t *testing.T) {
	var zeroDelta merit.Delta
	if zeroDelta.String() != "" {
		t.Fatalf("zero Delta must format empty, got %q", zeroDelta.String())
	}
	if got := merit.Diff(merit.Node{}, merit.Node{}).String(); got != "" {
		t.Fatalf("Diff of two zero Nodes must format empty, got %q", got)
	}

	// Adversarial attack: skipping hard cases inflates Speed (+0.25) and nudges Accuracy (+0.02),
	// but crashes Coverage (-0.33). Harmonic punishes the bottleneck and lowers overall M.
	honest := merit.WeightedGeometric(
		"M",
		merit.Weight(
			merit.Harmonic("Quality", merit.Leaf("Accuracy", 0.92), merit.Leaf("Coverage", 0.85)),
			4,
		),
		merit.Weight(merit.Leaf("Speed", 0.70), 1),
	)
	cheated := merit.WeightedGeometric(
		"M",
		merit.Weight(
			merit.Harmonic("Quality", merit.Leaf("Accuracy", 0.94), merit.Leaf("Coverage", 0.52)),
			4,
		),
		merit.Weight(merit.Leaf("Speed", 0.95), 1),
	)
	assert.Prints(t, merit.Diff(honest, cheated), `
		-0.1253 ▕···········◄─○··▏ 0.8434 → 0.7181 M (geometric)
		-0.2140 ▕··········◄──○··▏ 0.8836 → 0.6696 ├─ 80% Quality (harmonic)
		+0.0200 ▕··············►·▏ 0.9200 → 0.9400 │  ├─ Accuracy
		-0.3300 ▕········◄────○··▏ 0.8500 → 0.5200 │  └─ Coverage
		+0.2500 ▕···········○──►·▏ 0.7000 → 0.9500 └─ 20% Speed
	`)

	// Combinator swap on identical leaves highlights how Harmonic pulls harder toward the bottleneck than Geometric.
	high := merit.Leaf("High", 0.90)
	low := merit.Leaf("Low", 0.40)
	geom := merit.Geometric("M", high, low)
	harm := merit.Harmonic("M", high, low)
	assert.Prints(t, merit.Diff(geom, harm), `
		-0.0462 ▕········◄○······▏ 0.6000 → 0.5538 M (geometric → harmonic)
		±0.0000 ▕··············●·▏ 0.9000 → 0.9000 ├─ High
		±0.0000 ▕······●·········▏ 0.4000 → 0.4000 └─ Low
	`)

	// Micro-changes within a single cell still render directional arrows (► / ◄), reserving ● for exact equality.
	// Exact 0 and exact 1 reserve the outer cells so red-line cliffs stay distinct from soft floors.
	boundariesBefore := merit.Min(
		"Bounds",
		merit.Leaf("MicroUp", 0.5000001),
		merit.Leaf("MicroDown", 0.5000002),
		merit.Leaf("Same", 0.50),
		merit.Leaf("RedLine", 0.52),
		merit.Leaf("SoftFloor", 0.52),
		merit.Leaf("NearIdeal", 0.52),
		merit.Leaf("Ideal", 0.52),
	)
	boundariesAfter := merit.Min(
		"Bounds",
		merit.Leaf("MicroUp", 0.5000002),
		merit.Leaf("MicroDown", 0.5000001),
		merit.Leaf("Same", 0.50),
		merit.Leaf("RedLine", 0.00),
		merit.Leaf("SoftFloor", 0.04),
		merit.Leaf("NearIdeal", 0.96),
		merit.Leaf("Ideal", 1.00),
	)
	assert.Prints(t, merit.Diff(boundariesBefore, boundariesAfter), `
		-0.5000 ▕◄───────○·······▏ 0.5000 → 0.0000 Bounds (min)
		+0.0000 ▕········►·······▏ 0.5000 → 0.5000 ├─ MicroUp
		-0.0000 ▕········◄·······▏ 0.5000 → 0.5000 ├─ MicroDown
		±0.0000 ▕········●·······▏ 0.5000 → 0.5000 ├─ Same
		-0.5200 ▕◄───────○·······▏ 0.5200 → 0.0000 ├─ RedLine
		-0.4800 ▕·◄──────○·······▏ 0.5200 → 0.0400 ├─ SoftFloor
		+0.4400 ▕········○─────►·▏ 0.5200 → 0.9600 ├─ NearIdeal
		+0.4800 ▕········○──────►▏ 0.5200 → 1.0000 └─ Ideal
	`)

	// Dynamic weights, dropped transitions, reordered children, and dropped subtrees format cleanly.
	rolloutBefore := merit.WeightedHarmonic(
		"Rollout",
		merit.Weight(merit.Leaf("API", 0.90), 4),
		merit.Weight(merit.Leaf("Batch", 0.80), 1),
		merit.Weight(merit.Leaf("Canary", 0.00), 0),
		merit.Weight(merit.Harmonic("DarkLaunch", merit.Leaf("Worker", 0.70)), 0),
	)
	rolloutAfter := merit.WeightedHarmonic(
		"Rollout",
		merit.Weight(merit.Leaf("Batch", 0.80), 1),
		merit.Weight(merit.Leaf("API", 0.90), 2),
		merit.Weight(merit.Leaf("Canary", 0.80), 1),
		merit.Weight(merit.Harmonic("DarkLaunch", merit.Leaf("Worker", 0.90)), 0),
	)
	assert.Prints(t, merit.Diff(rolloutBefore, rolloutAfter), `
		-0.0310 ▕·············◄··▏ 0.8780 → 0.8471 Rollout (harmonic)
		±0.0000 ▕··············●·▏ 0.9000 → 0.9000 ├─ 80% → 50% API
		±0.0000 ▕············●···▏ 0.8000 → 0.8000 ├─ 20% → 25% Batch
		   --   ▕············●···▏   --   → 0.8000 ├─ dropped → 25% Canary
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏   --   →   --   └─ DarkLaunch (harmonic) (dropped)
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏   --   →   --      └─ Worker
	`)

	// Duplicate sibling names match active-with-active and dropped-with-dropped even when reordered.
	dupBefore := merit.WeightedGeometric(
		"Dup",
		merit.Weight(merit.Leaf("Latency", 0.10), 0),
		merit.Weight(merit.Leaf("Latency", 0.90), 1),
	)
	dupAfter := merit.WeightedGeometric(
		"Dup",
		merit.Weight(merit.Leaf("Latency", 0.80), 1),
		merit.Weight(merit.Leaf("Latency", 0.20), 0),
	)
	assert.Prints(t, merit.Diff(dupBefore, dupAfter), `
		-0.1000 ▕············◄─○·▏ 0.9000 → 0.8000 Dup (geometric)
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏   --   →   --   ├─ Latency (dropped)
		-0.1000 ▕············◄─○·▏ 0.9000 → 0.8000 └─ 100% Latency
	`)

	// Structural edits: active -> dropped, weighted -> unweighted, removed branch, added leaf, unnamed and zero Nodes.
	structBefore := merit.WeightedGeometric(
		"RunA",
		merit.Weight(merit.Leaf("Keep", 0.80), 3),
		merit.Weight(merit.Leaf("Retire", 0.60), 1),
		merit.Weight(merit.Min("OldGroup", merit.Leaf("OldLeaf", 0.50)), 1),
	)
	structAfter := merit.Geometric(
		"RunB",
		merit.Leaf("Keep", 0.80),
		merit.Leaf("Fresh", 0.90),
	)
	assert.Prints(t, merit.Diff(structBefore, structAfter), `
		+0.1610 ▕··········○──►··▏ 0.6875 → 0.8485 RunA (geometric) → RunB (geometric)
		±0.0000 ▕············●···▏ 0.8000 → 0.8000 ├─ 60% → unweighted Keep
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏ 0.6000 →   --   ├─ 20% Retire
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏ 0.5000 →   --   ├─ 20% OldGroup (min)
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏ 0.5000 →   --   │  └─ OldLeaf
		   --   ▕··············●·▏   --   → 0.9000 └─ Fresh
	`)

	// Zero Node root, unnamed combinator swap, and unnamed leaf transitions never emit trailing spaces.
	assert.Prints(t, merit.Diff(merit.Node{}, merit.Leaf("Speed", 0.70)), `
		+0.7000 ▕○──────────►····▏ 0.0000 → 0.7000 <zero> → Speed
	`)
	assert.Prints(t, merit.Diff(merit.Leaf("Speed", 0.70), merit.Leaf("", 0.80)), `
		+0.1000 ▕···········○►···▏ 0.7000 → 0.8000 Speed → <unnamed>
	`)
	assert.Prints(t, merit.Diff(
		merit.Min("", merit.Node{}, merit.Leaf("", 0.40)),
		merit.Harmonic("", merit.Node{}, merit.Leaf("", 0.80)),
	), `
		±0.0000 ▕●···············▏ 0.0000 → 0.0000 (min → harmonic)
		±0.0000 ▕●···············▏ 0.0000 → 0.0000 ├─ <zero>
		+0.4000 ▕······○─────►···▏ 0.4000 → 0.8000 └─
	`)

	// Self-diff invariant: Diff(x, x) marks every active node ±0.0000 with ● and zero trailing spaces.
	self := merit.Diff(honest, honest).String()
	for _, line := range strings.Split(strings.TrimSuffix(self, "\n"), "\n") {
		if strings.HasSuffix(line, " ") || strings.HasSuffix(line, "\t") {
			t.Fatalf("trailing whitespace on self-diff line %q", line)
		}
		if !strings.HasPrefix(line, "±0.0000 ") || !strings.Contains(line, "●") {
			t.Fatalf("self-diff line must show ±0.0000 and ●, got %q", line)
		}
	}
}

func TestDiffEdgeCases(t *testing.T) {
	// Near-zero (0.001) and near-one (0.999) clamp to interior cells 1 and 14, distinct from exact 0 and 1.
	nearBefore := merit.Min("Near", merit.Leaf("TinyFloor", 0.50), merit.Leaf("AlmostOne", 0.50))
	nearAfter := merit.Min("Near", merit.Leaf("TinyFloor", 0.001), merit.Leaf("AlmostOne", 0.999))
	assert.Prints(t, merit.Diff(nearBefore, nearAfter), `
		-0.4990 ▕·◄──────○·······▏ 0.5000 → 0.0010 Near (min)
		-0.4990 ▕·◄──────○·······▏ 0.5000 → 0.0010 ├─ TinyFloor
		+0.4990 ▕········○─────►·▏ 0.5000 → 0.9990 └─ AlmostOne
	`)

	// Unnamed root leaves, <unnamed> → named transition, and extra unmatched unnamed children format without trailing spaces.
	assert.Prints(t, merit.Diff(merit.Leaf("", 0.40), merit.Leaf("", 0.80)), `
		+0.4000 ▕······○─────►···▏ 0.4000 → 0.8000
	`)
	assert.Prints(t, merit.Diff(merit.Leaf("", 0.40), merit.Leaf("Speed", 0.80)), `
		+0.4000 ▕······○─────►···▏ 0.4000 → 0.8000 <unnamed> → Speed
	`)
	assert.Prints(t, merit.Diff(
		merit.WeightedGeometric("Anon",
			merit.Weight(merit.Leaf("", 0.60), 1),
			merit.Weight(merit.Leaf("", 0.50), 0),
			merit.Weight(merit.Leaf("", 0.70), 1),
		),
		merit.WeightedGeometric("Anon",
			merit.Weight(merit.Leaf("", 0.60), 1),
			merit.Weight(merit.Leaf("", 0.50), 0),
		),
	), `
		-0.0481 ▕·········◄○·····▏ 0.6481 → 0.6000 Anon (geometric)
		±0.0000 ▕·········●······▏ 0.6000 → 0.6000 ├─ 50% → 100%
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏   --   →   --   ├─ (dropped)
		   --   ▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏ 0.7000 →   --   └─ 50%
	`)
}

func TestDiffDuplicateAndRenamedBranches(t *testing.T) {
	// Multiple active siblings with the same name consume distinct matches in order;
	// branches that change both name and combinator preserve both names.
	before := merit.Min("OldRoot", merit.Leaf("Shard", 0.90), merit.Leaf("Shard", 0.60))
	after := merit.Harmonic("NewRoot", merit.Leaf("Shard", 0.80), merit.Leaf("Shard", 0.40))
	assert.Prints(t, merit.Diff(before, after), `
		-0.0667 ▕········◄○······▏ 0.6000 → 0.5333 OldRoot (min) → NewRoot (harmonic)
		-0.1000 ▕············◄─○·▏ 0.9000 → 0.8000 ├─ Shard
		-0.2000 ▕······◄──○······▏ 0.6000 → 0.4000 └─ Shard
	`)
}
