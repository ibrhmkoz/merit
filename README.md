# merit

Compose `[0, 1]` Harrington desirability scores (a common scale where `0` is unacceptable and `1` is ideal) into an inspectable figure of merit. Zero dependencies.

[![Go Reference](https://pkg.go.dev/badge/github.com/ibrhmkoz/merit.svg)](https://pkg.go.dev/github.com/ibrhmkoz/merit)

```sh
go get github.com/ibrhmkoz/merit
```

## Example

Map each raw signal and its red-line cliff to `[0, 1]` once at the `Leaf` boundary (`0` = unacceptable, `1` = ideal). Compose them into a tree you can print and query.

```go
func httpErrors(rate float64) merit.Node {
    if rate < 0 || rate > 0.05 { // Red line lives at the leaf boundary.
        return merit.Leaf("HTTP5xx", 0)
    }
    return merit.Leaf("HTTP5xx", math.Exp(-rate/0.02))
}

quality := merit.Harmonic("Quality",
    merit.Leaf("Accuracy", 0.92),
    merit.Leaf("Coverage", 0.85),
)

m := merit.WeightedGeometric("M",
    merit.Weight(quality, 4),
    merit.Weight(merit.Leaf("Speed", 0.70), 1),
)

fmt.Print(m)
fmt.Printf("quality only: %.4f\n", m.At("Quality").Score())
```

```text
0.8434 ▕████████▍ ▏ M (geometric)
0.8836 ▕████████▉ ▏ ├─ 80% Quality (harmonic)
0.9200 ▕█████████▎▏ │  ├─ Accuracy
0.8500 ▕████████▌ ▏ │  └─ Coverage
0.7000 ▕███████   ▏ └─ 20% Speed
quality only: 0.8836
```

## Design

### 1. Flat Trees, One Boundary

Different signals speak different units. Latency uses milliseconds, error rates use ratios, and retries use counts. Every node in `merit` speaks one unit (`[0, 1]` Harrington desirability).

Keep raw measurements and red lines inside `Leaf` constructors. Do not split a tree into taxonomy folders like `Guardrails` vs. `Utility`. Every branch must express a real trade-off.

```text
No (taxonomy folders, duplicate reads):       Yes (flat tree, one leaf per signal):

M                                             M (geometric)
├─ Guardrails                                 ├─ Quality (harmonic)
│  ├─ HTTP5xxRedLine                          │  ├─ Accuracy  (red line + curve)
│  └─ LatencyRedLine                          │  └─ Coverage  (red line + curve)
└─ Utility                                    └─ Speed        (red line + curve)
   ├─ HTTP5xxScore
   └─ LatencyScore
```

### 2. Only Three Combinators

Like Dijkstra banning `GOTO`, `merit` removes operators that silently break composition. Every combinator obeys two invariants:

1. **Idempotent.** `op(x, ..., x) = x`. Adding children never shrinks or inflates the scale.
2. **Continuously zero-absorbing.** As any active child approaches `0`, the result smoothly approaches `0`. `0` is not a magic sentinel. It is the continuous bottom of `[0, 1]`.

Only three trade-offs remain:

| Combinator | Trade-off | `(0.90, 0.40)` | Use when |
| :--- | :--- | :---: | :--- |
| `Min` | Strict floor | `0.4000` | The weakest child sets the score. |
| `Harmonic` / `WeightedHarmonic` | Bottleneck, smooth gradient | `0.5538` | Precision/recall pairs (F1), flat rollout trees where one bad signal must stand out. |
| `Geometric` / `WeightedGeometric` | Proportional (constant elasticity) | `0.6000` | Distinct axes like Quality vs. Speed. A 10% drop has the same relative cost everywhere. |

Weights are relative and normalized automatically (`4:1` equals `0.80:0.20`). Non-positive or non-finite weights drop out cleanly and render a muted gutter.

#### Excluded on Purpose

| Excluded | Concrete failure | Why it is gone |
| :--- | :--- | :--- |
| `Product` | Ten healthy `0.90` leaves -> `0.90^10 = 0.35` | Not idempotent. Adding a leaf shrinks every existing score. |
| `Max` | `Max(1.0, 0.0) = 1.0` | 1-veto hides broken siblings. Put fallback checks inside a `Leaf`. |
| `Arithmetic` | `(0.00, 1, 1, 1, 1) = 0.80` | Masks an unacceptable child. Use a positive `Leaf` floor (e.g. `0.05`) for soft penalties. |
| `Power(p)` | `p = -0.43` vs. `p = +0.01` | Arbitrary knobs invite overfitting and hide where zero-absorption ends. |

Degradation on `(x, 1, 1, 1, 1)` as one leaf approaches `0`:

| Operator | `x = 0.01` | `x = 0.0001` | `x = 0.00` |
| :--- | :---: | :---: | :---: |
| `Min` | `0.010` | `0.0001` | `0.000` |
| `Harmonic` | `0.048` | `0.0005` | `0.000` |
| `Geometric` | `0.398` | `0.1585` | `0.000` |
| `Arithmetic` *(excluded)* | `0.802` | `0.8000` | `0.800` |

### 3. Test Your Metric Like Software

Every metric invites gaming (Goodhart's law). Snapshot the math visually instead of guessing from isolated floats.

Plot leaf curves with `merit.Curve(httpErrors, 0, 0.07)` to spot steep cliffs before small measurement jitter zeroes out a run:

```text
     ┌────────────────────────────────┐ HTTP5xx
1.00 ┤█▄                              │
     │███▅▁                           │
0.50 ┤█████▇▄▂                        │
     │█████████▆▅▄▂▁                  │
0.00 ┤███████████████▇▇▆▅▅▄▄▃         │
     └────────────────────────────────┘
      0           0.035           0.07
```

Compare honest vs. adversarial runs with `merit.Diff(honest, cheated)` to see every trade-off vector at once:

```text
-0.1253 ▕···········◄─○··▏ 0.8434 → 0.7181 M (geometric)
-0.2140 ▕··········◄──○··▏ 0.8836 → 0.6696 ├─ 80% Quality (harmonic)
+0.0200 ▕··············►·▏ 0.9200 → 0.9400 │  ├─ Accuracy
-0.3300 ▕········◄────○··▏ 0.8500 → 0.5200 │  └─ Coverage
+0.2500 ▕···········○──►·▏ 0.7000 → 0.9500 └─ 20% Speed
```

- **Adversarial attacks.** Skip hard inputs to look fast. Relabel failures as timeouts. Snapshot `merit.Diff(honest, cheated)` to verify the cheat loses.
- **Golden pairs.** Pick `(better, worse)` runs where human judgment is certain, and assert `Evaluate(better).Score() > Evaluate(worse).Score()`.
- **Boundaries and jitter.** Assert behavior on `0`, `NaN`, `Inf`, negative inputs, and small timing noise.

## License

MIT
