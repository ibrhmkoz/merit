---
name: merit
description: Design, compose, and stress-test a composite [0, 1] figure of merit in Go using github.com/ibrhmkoz/merit. Use when building an evaluation metric, rollout health score, benchmark score, or auditing an existing metric for Goodhart gaming, taxonomy bloat, or broken trade-offs.
---

# Designing Metrics with `merit`

Build the metric bottom-up in four steps. Do not skip step 4.

## 1. Convert Raw Signals at the Leaf Boundary

Every raw signal enters the tree once, through one `merit.Leaf(name, score)` constructor.
Put both the desirability curve and any red-line cliff inside that constructor.

- `0` means unacceptable. `1` means ideal.
- Handle `NaN`, `Inf`, negative numbers, and missing data at the leaf.
- Soft failures that should not pull the root to `0` stop at a positive floor (for example `0.05` or `0.15`). Reserve `0` for real red lines.
- Fallback checks ("primary or replica succeeded") happen inside the leaf, never as an OR node in the tree.

```go
func httpErrors(rate float64) merit.Node {
    if math.IsNaN(rate) || rate < 0 || rate > 0.05 {
        return merit.Leaf("HTTP5xx", 0)
    }
    return merit.Leaf("HTTP5xx", math.Exp(-rate/0.02))
}
```

Snapshot the leaf curve with `merit.Curve(httpErrors, 0, 0.07)` to verify the slope and red-line cliff visually instead of checking a few isolated numbers.

Everything above `Leaf` sees only `[0, 1]` nodes. Never read raw inputs or re-check guardrails in a branch.

## 2. Keep the Tree Flat

Every branch node must express a real trade-off. Do not add taxonomy folders.

- No `Guardrails` vs. `Utility` split.
- No grouping folders (`Health`, `Reliability`, `Misc`) that only sort names.
- Never read the same raw signal in two leaves.

Extra nesting distorts effective weights and hides bottlenecks.

## 3. Pick the Combinator by Trade-off

`merit` provides three idempotent, continuously zero-absorbing combinators:

| Combinator | Behavior | Use for |
| :--- | :--- | :--- |
| `Min` | Strict floor, zero compensation | Hard invariants where the weakest child defines the score. |
| `Harmonic` / `WeightedHarmonic` | Bottleneck-focused, smooth gradient | Precision/recall pairs (F1), or flat multi-signal DAGs (e.g. rollout health) where one bad leaf must stand out. |
| `Geometric` / `WeightedGeometric` | Proportional trade-off (constant elasticity) | Balancing distinct axes (e.g. Quality vs. Speed) where a 10% drop should carry fixed relative cost. |

Weights are relative and normalized automatically (`4:1` equals `0.80:0.20`). Non-positive or non-finite weights drop out cleanly.

Never re-implement `Product` (adding a child shrinks all scores), `Max` / OR (one `1.0` hides broken siblings), or `Arithmetic` (strong siblings mask a `0.0` child).

## 4. Attack the Metric Like Software

Every metric invites gaming (Goodhart's law). Write tests that try to break your `Evaluate` function before trusting it.

1. **Adversarial attacks.** Simulate concrete cheats against your domain.
   - Skipping hard cases to look fast.
   - Relabeling failures as timeouts or unknowns.
   - Trading a big quality drop for a small speed gain.
   Assert that the cheated run scores strictly lower (or `0`), and snapshot `merit.Diff(honest, cheated)` to see the exact trade-off vectors.
2. **Golden pairs.** Write 10–20 `(better, worse)` pairs where human judgment is certain. Assert `Evaluate(better).Score() > Evaluate(worse).Score()`.
3. **Boundaries and jitter.** Test `0`, `NaN`, `Inf`, negative inputs, exact red-line thresholds, and small measurement noise (e.g. 1% timing jitter).
4. **Visual snapshots.** Assert on `node.String()`, `merit.Diff(before, after)`, and `merit.Curve(leafFn, min, max)` so readers see tree shapes, movement vectors, and cliff boundaries at a glance.

## Review Checklist

Before finishing, verify every item:

- [ ] Every raw measurement and red line is read once, inside its `Leaf` function.
- [ ] Leaf curves are snapshotted with `merit.Curve` to catch unintended steep cliffs.
- [ ] Zero taxonomy folders (`Guardrails`, `Utility`, `Misc`).
- [ ] Every branch uses `Min`, `Harmonic`, or `Geometric` for a stated reason.
- [ ] Soft non-fatal leaves use a positive floor instead of masking in a parent.
- [ ] Tests include adversarial gaming attacks (`merit.Diff`), golden pairs, boundary inputs, and tree snapshots.
