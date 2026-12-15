// Package merit composes [0, 1] Harrington desirability leaves into an inspectable tree.
//
// Different signals speak different units: latency in milliseconds, error rates in percent, counts in integers.
// Map each raw signal and its red-line cliff to [0, 1] once at the [Leaf] boundary.
// Here 0 means unacceptable and 1 means ideal. The rest of the tree sees only [0, 1] scores.
//
// Build metrics from small composable nodes instead of one monolith.
// Keep the tree flat. Skip folder nodes that only group names without a real trade-off.
//
//	m := merit.WeightedGeometric("M",
//		merit.Weight(merit.Harmonic("Quality", merit.Leaf("Accuracy", 0.92), merit.Leaf("Coverage", 0.85)), 4),
//		merit.Weight(merit.Leaf("Speed", 0.70), 1),
//	)
//
// Every combinator is idempotent: combining equal scores x always yields x.
// Cumulative operators like Product are excluded because adding a child shrinks every score.
// Masking operators like Max and Arithmetic are excluded because one high score hides a broken sibling.
//
// Only three trade-offs remain: [Min] (strict floor), [Harmonic] (bottleneck), and [Geometric] (proportional).
// Treat the composed metric like software. Attack it with adversarial inputs and verify it resists gaming.
package merit
