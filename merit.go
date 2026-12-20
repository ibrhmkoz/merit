package merit

import (
	"fmt"
	"math"
	"strings"
)

// Weighted pairs a child node with its relative weight at a weighted combinator.
type Weighted struct {
	Node   Node
	Weight float64
}

// Weight pairs a node with a relative weight for weighted mean combinators.
func Weight(node Node, weight float64) Weighted {
	return Weighted{Node: node, Weight: weight}
}

// Node is an evaluated [0, 1] utility node in a score tree. The zero value scores 0.
type Node struct {
	_ [0]func() // prevent accidental pointer comparison via ==
	e *entry
}

type combinator string

const (
	opLeaf      combinator = ""
	opMin       combinator = "min"
	opHarmonic  combinator = "harmonic"
	opGeometric combinator = "geometric"
)

type weightKind uint8

const (
	weightNone weightKind = iota
	weightActive
	weightDropped
)

type entry struct {
	name     string
	op       combinator
	score    float64
	children []edge
}

type edge struct {
	node   *entry // nil represents a zero Node child
	kind   weightKind
	weight float64 // normalized [0, 1] when kind == weightActive
}

// IsZero reports whether n is the zero Node (missing or uninitialized).
func (n Node) IsZero() bool {
	return n.e == nil
}

// Name returns the node's name, or "" for the zero Node.
func (n Node) Name() string {
	if n.e == nil {
		return ""
	}
	return n.e.name
}

// Score returns the node's evaluated [0, 1] score, or 0 for the zero Node.
func (n Node) Score() float64 {
	if n.e == nil {
		return 0
	}
	return n.e.score
}

// At finds the first active node with the given name in pre-order traversal (root first).
// Dropped branches and zero Node children are skipped. Returns the zero Node if not found.
func (n Node) At(name string) Node {
	if n.e == nil {
		return Node{}
	}
	return Node{e: n.e.find(name)}
}

// String formats the score subtree with a fixed-width [0, 1] score and bar gutter on the left,
// followed by box-drawing tree connectors, combinator names, and normalized weights.
// Bars reflect the unrounded score, reserving empty and full bars for exact 0 and 1.
func (n Node) String() string {
	if n.e == nil {
		return ""
	}
	var out strings.Builder
	n.e.writeRoot(&out)
	return out.String()
}

// Leaf constructs an atomic [0, 1] node, clamping out-of-range scores and mapping NaN to 0.
func Leaf(name string, score float64) Node {
	return Node{e: &entry{name: name, score: clamp01(score)}}
}

// Min selects the weakest child with zero compensation.
func Min(name string, children ...Node) Node {
	if len(children) == 0 {
		return branch(name, opMin, 0, nil)
	}
	lowest := children[0].Score()
	for _, child := range children[1:] {
		lowest = min(lowest, child.Score())
	}
	return branch(name, opMin, lowest, unweightedEdges(children))
}

// Harmonic computes the equal-weight harmonic mean for bottleneck pairs.
func Harmonic(name string, children ...Node) Node {
	return combineEqual(name, opHarmonic, children, harmonicTerms)
}

// WeightedHarmonic computes the weighted harmonic mean with positive weights normalized to 1.
// Non-positive or non-finite weights drop out.
func WeightedHarmonic(name string, children ...Weighted) Node {
	return combineWeighted(name, opHarmonic, children, harmonicTerms)
}

// Geometric computes the equal-weight geometric mean for proportional trade-offs.
func Geometric(name string, children ...Node) Node {
	return combineEqual(name, opGeometric, children, geometricTerms)
}

// WeightedGeometric computes the weighted geometric mean with positive weights normalized to 1.
// Non-positive or non-finite weights drop out.
func WeightedGeometric(name string, children ...Weighted) Node {
	return combineWeighted(name, opGeometric, children, geometricTerms)
}

type term struct {
	score  float64
	weight float64
}

func combineEqual(name string, op combinator, children []Node, reduce func([]term) float64) Node {
	if len(children) == 0 {
		return branch(name, op, 0, nil)
	}
	weight := 1 / float64(len(children))
	terms := make([]term, len(children))
	for i, child := range children {
		terms[i] = term{score: child.Score(), weight: weight}
	}
	return branch(name, op, reduce(terms), unweightedEdges(children))
}

func combineWeighted(name string, op combinator, children []Weighted, reduce func([]term) float64) Node {
	terms, edges := normalizeWeights(children)
	if len(terms) == 0 {
		return branch(name, op, 0, edges)
	}
	return branch(name, op, reduce(terms), edges)
}

func normalizeWeights(children []Weighted) ([]term, []edge) {
	var maxWeight float64
	for _, child := range children {
		if isActiveWeight(child.Weight) {
			maxWeight = max(maxWeight, child.Weight)
		}
	}

	// Scale by maxWeight before summing so large weights like 1e308 do not overflow to +Inf.
	var scaledTotal float64
	for _, child := range children {
		if isActiveWeight(child.Weight) {
			scaledTotal += child.Weight / maxWeight
		}
	}

	var terms []term
	edges := make([]edge, len(children))
	for i, child := range children {
		if isActiveWeight(child.Weight) {
			weight := (child.Weight / maxWeight) / scaledTotal
			terms = append(terms, term{score: child.Node.Score(), weight: weight})
			edges[i] = edge{node: child.Node.e, kind: weightActive, weight: weight}
		} else {
			edges[i] = edge{node: child.Node.e, kind: weightDropped}
		}
	}
	return terms, edges
}

func isActiveWeight(weight float64) bool {
	return weight > 0 && !math.IsInf(weight, 1)
}

func unweightedEdges(children []Node) []edge {
	edges := make([]edge, len(children))
	for i, child := range children {
		edges[i] = edge{node: child.e, kind: weightNone}
	}
	return edges
}

func scoreBounds(terms []term) (lo, hi float64) {
	lo, hi = terms[0].score, terms[0].score
	for _, t := range terms[1:] {
		lo = min(lo, t.score)
		hi = max(hi, t.score)
	}
	return lo, hi
}

func harmonicTerms(terms []term) float64 {
	lo, hi := scoreBounds(terms)
	if lo == 0 || lo == hi {
		return lo
	}
	// Scale reciprocals by lo so tiny positive scores like 1e-310 never overflow to +Inf.
	var reciprocal float64
	for _, t := range terms {
		reciprocal += t.weight * (lo / t.score)
	}
	return min(hi, max(lo, lo/reciprocal))
}

func geometricTerms(terms []term) float64 {
	lo, hi := scoreBounds(terms)
	if lo == 0 || lo == hi {
		return lo
	}
	var logSum float64
	for _, t := range terms {
		logSum += t.weight * math.Log(t.score)
	}
	return min(hi, max(lo, math.Exp(logSum)))
}

func branch(name string, op combinator, score float64, children []edge) Node {
	return Node{e: &entry{name: name, op: op, score: score, children: children}}
}

func (e *entry) find(name string) *entry {
	if e == nil {
		return nil
	}
	if e.name == name {
		return e
	}
	for i := range e.children {
		if e.children[i].kind == weightDropped {
			continue
		}
		if found := e.children[i].node.find(name); found != nil {
			return found
		}
	}
	return nil
}

func (e *entry) writeRoot(out *strings.Builder) {
	fmt.Fprintf(out, "%.4f %s", e.score, bar(e.score))
	if label := e.label(); label != "" {
		out.WriteByte(' ')
		out.WriteString(label)
	}
	out.WriteByte('\n')
	e.writeChildren(out, "")
}

func (e *entry) writeChildren(out *strings.Builder, prefix string) {
	if e == nil {
		return
	}
	for i := range e.children {
		c := &e.children[i]
		connector, nextPrefix := "├─", prefix+"│  "
		if i == len(e.children)-1 {
			connector, nextPrefix = "└─", prefix+"   "
		}

		var score float64
		label := "<zero>"
		if c.node != nil {
			score = c.node.score
			label = c.node.label()
		}

		fmt.Fprintf(out, "%.4f %s %s%s", score, bar(score), prefix, connector)
		var parts []string
		switch c.kind {
		case weightNone:
			if label != "" {
				parts = append(parts, label)
			}
		case weightActive:
			parts = append(parts, formatWeight(c.weight))
			if label != "" {
				parts = append(parts, label)
			}
		case weightDropped:
			if label != "" {
				parts = append(parts, label)
			}
			parts = append(parts, "(dropped)")
		}
		if len(parts) > 0 {
			out.WriteByte(' ')
			out.WriteString(strings.Join(parts, " "))
		}
		out.WriteByte('\n')

		c.node.writeChildren(out, nextPrefix)
	}
}

func formatWeight(weight float64) string {
	// Reserve 100% for a single active child and <1% for sub-0.5% active weights.
	pct := int(math.Round(weight * 100))
	switch {
	case pct <= 0:
		return "<1%"
	case pct >= 100 && weight < 1:
		return "99%"
	default:
		return fmt.Sprintf("%2d%%", pct)
	}
}

func (e *entry) label() string {
	switch {
	case e.op == opLeaf:
		return e.name
	case e.name == "":
		return fmt.Sprintf("(%s)", e.op)
	default:
		return fmt.Sprintf("%s (%s)", e.name, e.op)
	}
}

func bar(score float64) string {
	// Reserve 0 and 10 cells for exact 0 and 1 so soft floors stay distinct from red-line cliffs.
	var filled int
	switch {
	case score <= 0:
		filled = 0
	case score >= 1:
		filled = 10
	default:
		filled = max(1, min(9, int(math.Round(score*10))))
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
}

func clamp01(score float64) float64 {
	if math.IsNaN(score) || score <= 0 {
		return 0
	}
	return min(score, 1)
}
