# merit

Compose `[0, 1]` Harrington desirability scores into an inspectable figure of merit. Zero dependencies.

```sh
go get github.com/ibrhmkoz/merit
```

## The Problem

Real systems emit signals in incompatible units. Latency is in milliseconds. Error rate is a percentage. Queue depth is an integer.

You need one number to compare two builds, rollouts, or models. A hand-rolled formula quickly turns into an unreadable monolith. When the number drops from `0.84` to `0.71`, nobody knows why.

## Bottom-Up Design

`merit` builds metrics from four simple rules.

### 1. One Scale: `[0, 1]` Harrington Desirability

The **Harrington desirability scale** maps any measurement to `[0, 1]`. `0` means unacceptable. `1` means ideal. Every node in a `merit` tree—leaf or branch—speaks this same scale.

### 2. Raw Signals and Red Lines Stop at the Leaf Boundary

Convert each raw measurement once at the `Leaf` boundary. Put your hard cliffs (red lines) there too.

```go
func httpErrorRate(rate float64) merit.Node {
    if rate > 0.05 { // Red line: >5% 5xx is unacceptable.
        return merit.Leaf("HTTP5xx", 0)
    }
    return merit.Leaf("HTTP5xx", math.Exp(-rate/0.02))
}
```

Everything above `Leaf` sees only `[0, 1]` scores. No raw units leak into the tree. No branch node re-checks a guardrail.

### 3. Compose Small Pieces, Keep the Tree Flat

Build the final score from small nodes you can print and query.

```go
quality := merit.Harmonic("Quality",
    merit.Leaf("Accuracy", 0.92),
    merit.Leaf("Coverage", 0.85),
)

m := merit.WeightedGeometric("M",
    merit.Weight(quality, 4),
    merit.Weight(merit.Leaf("Speed", 0.70), 1),
)

fmt.Print(m)
```

Output:

```text
M: 0.8434
  Quality: 0.8836
    Accuracy: 0.9200
    Coverage: 0.8500
  Speed: 0.7000
```

Query any subtree directly with `m.At("Quality").Score()`.

Keep the tree flat. Avoid folder nodes that only group names (like `Infra`, `Backend`, `Misc`) without expressing a real trade-off. Extra nesting distorts effective weights and hides bottlenecks.

### 4. Only Three Combinators (Why So Small?)

Like Dijkstra banning `GOTO`, `merit` deliberately excludes operators that create silent failure modes.

Every combinator in `merit` obeys two invariants:
1. **Idempotent:** combining equal scores `x` always yields `x`.
2. **Continuously zero-absorbing:** as any active child approaches `0`, the result smoothly approaches `0`. `0` is not a special sentinel; it is the continuous bottom of `[0, 1]`.

Only three trade-offs earn their keep in daily metric design:

| Combinator | Trade-off | Example `(0.90, 0.40)` | When to use |
| :--- | :--- | :---: | :--- |
| `Min` | Strict floor (zero compensation) | `0.4000` | The weakest child defines the score. |
| `Harmonic` / `WeightedHarmonic` | Bottleneck-focused, smooth gradient | `0.5538` | Precision/recall pairs (F1), flat rollout DAGs where one bad signal must stand out. |
| `Geometric` / `WeightedGeometric` | Proportional trade-off (constant elasticity) | `0.6000` | Balancing distinct axes like Quality vs. Speed. A 10% drop has the same relative impact everywhere. |

#### What Is Excluded and Why

- **`Product` and `ProbOr` (non-idempotent):** Multiplying ten healthy `0.90` leaves gives `0.90^10 = 0.35`. Adding one new leaf shrinks every existing score and ripples through the whole tree.
- **`Max`, `Dual`, `CoHarmonic`, `CoGeometric` (1-veto / OR-like):** `Max(1.0, 0.0) = 1.0`. One perfect child hides every broken sibling. That hands an easy exploit to any optimizer. Real fallback checks belong at the `Leaf` boundary (`Leaf("AnyRegionUp", 1)`).
- **`Arithmetic` (masking):** On `(0.00, 1.00, 1.00, 1.00, 1.00)`, `Arithmetic` scores `0.80`. A completely unacceptable child gets masked by its siblings. If a signal should not pull the whole score to `0`, give its `Leaf` curve a positive floor (for example `0.05`) instead of breaking the tree's contract.
- **`Power(p)` (arbitrary exponent):** Nobody can justify `p = -0.43` from domain knowledge. Arbitrary exponents invite overfitting and hide the boundary where zero-absorption disappears (`p > 0`).

Compare how each mean reacts on `(x, 1, 1, 1, 1)` as one leaf degrades toward `0`:

| Operator | `x = 0.01` | `x = 0.0001` | `x = 0.00` |
| :--- | :---: | :---: | :---: |
| `Min` | `0.010` | `0.0001` | `0.000` |
| `Harmonic` | `0.048` | `0.0005` | `0.000` |
| `Geometric` | `0.398` | `0.1585` | `0.000` |
| `Arithmetic` *(excluded)* | `0.802` | `0.8000` | `0.800` |

## Treat Your Metric Like Software

Every metric invites gaming (Goodhart's law). Test your metric the way you test production code:

- **Adversarial scenarios:** Try to break your own metric. What happens if the system skips hard work to look fast? What happens if it hides errors as timeouts?
- **Golden pairs:** Write `(A, B)` pairs where human judgment is certain that `A` is better than `B`, and assert `Evaluate(A).Score() > Evaluate(B).Score()`.
- **Boundary and noise checks:** Test `0`, `NaN`, `Inf`, negative inputs, and small measurement jitter.

## API

```go
type Key string
type Node struct { ... }     // Name(), Score(), At(Key), String()
type Weighted struct { Node Node; Weight float64 }

func Leaf(key Key, score float64) Node
func Weight(node Node, weight float64) Weighted

func Min(key Key, children ...Node) Node
func Harmonic(key Key, children ...Node) Node
func WeightedHarmonic(key Key, children ...Weighted) Node
func Geometric(key Key, children ...Node) Node
func WeightedGeometric(key Key, children ...Weighted) Node
```

Weights are relative and normalized automatically (`Weight(a, 4), Weight(b, 1)` equals `0.80:0.20`). Non-positive or non-finite weights drop out cleanly.

## License

MIT
