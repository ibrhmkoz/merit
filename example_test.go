package merit_test

import (
	"fmt"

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
	// M: 0.8434
	//   Quality: 0.8836
	//     Accuracy: 0.9200
	//     Coverage: 0.8500
	//   Speed: 0.7000
	// quality only: 0.8836
}
