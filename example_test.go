package merit_test

import (
	"fmt"
	"math"

	"github.com/ibrhmkoz/merit"
)

func Example() {
	// Map raw signals and red-line cliffs to [0, 1] at Leaf boundaries.
	accuracy := merit.Leaf("Accuracy", 0.92)
	coverage := merit.Leaf("Coverage", 0.85)
	speed := merit.Leaf("Speed", 0.70)

	// Compose small, inspectable nodes with explicit trade-offs.
	quality := merit.Harmonic("Quality", accuracy, coverage)
	overall := merit.WeightedGeometric(
		"M",
		merit.Weight(quality, 4),
		merit.Weight(speed, 1),
	)

	fmt.Print(overall)
	fmt.Printf("quality only: %.4f\n", overall.At("Quality").Score())
	// Output:
	// 0.8434 ▕████████▍ ▏ M (geometric)
	// 0.8836 ▕████████▉ ▏ ├─ 80% Quality (harmonic)
	// 0.9200 ▕█████████▎▏ │  ├─ Accuracy
	// 0.8500 ▕████████▌ ▏ │  └─ Coverage
	// 0.7000 ▕███████   ▏ └─ 20% Speed
	// quality only: 0.8836
}

func ExampleDiff() {
	evaluate := func(accuracy, coverage, speed float64) merit.Node {
		quality := merit.Harmonic("Quality",
			merit.Leaf("Accuracy", accuracy),
			merit.Leaf("Coverage", coverage),
		)
		return merit.WeightedGeometric("M",
			merit.Weight(quality, 4),
			merit.Weight(merit.Leaf("Speed", speed), 1),
		)
	}

	// Adversarial run skips hard inputs: Speed jumps, Coverage drops, and M falls.
	honest := evaluate(0.92, 0.85, 0.70)
	cheated := evaluate(0.94, 0.52, 0.95)
	fmt.Print(merit.Diff(honest, cheated))
	// Output:
	// -0.1253 ▕···········◄─○··▏ 0.8434 → 0.7181 M (geometric)
	// -0.2140 ▕··········◄──○··▏ 0.8836 → 0.6696 ├─ 80% Quality (harmonic)
	// +0.0200 ▕··············►·▏ 0.9200 → 0.9400 │  ├─ Accuracy
	// -0.3300 ▕········◄────○··▏ 0.8500 → 0.5200 │  └─ Coverage
	// +0.2500 ▕···········○──►·▏ 0.7000 → 0.9500 └─ 20% Speed
}

func ExampleCurve() {
	httpErrors := func(rate float64) merit.Node {
		if rate < 0 || rate > 0.05 {
			return merit.Leaf("HTTP5xx", 0)
		}
		return merit.Leaf("HTTP5xx", math.Exp(-rate/0.02))
	}

	fmt.Print(merit.Curve(httpErrors, 0, 0.07))
	// Output:
	//      ┌────────────────────────────────┐ HTTP5xx
	// 1.00 ┤█▄                              │
	//      │███▅▁                           │
	// 0.50 ┤█████▇▄▂                        │
	//      │█████████▆▅▄▂▁                  │
	// 0.00 ┤███████████████▇▇▆▅▅▄▄▃         │
	//      └────────────────────────────────┘
	//       0           0.035           0.07
}
