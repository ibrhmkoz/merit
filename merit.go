package merit

import (
	"fmt"
	"math"
	"strings"
)

type Key string

func (k Key) String() string { return string(k) }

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
	e *entry
}

type entry struct {
	key      Key
	score    float64
	children []entry
}

func (n Node) Name() string {
	if n.e == nil {
		return ""
	}
	return string(n.e.key)
}

func (n Node) Score() float64 {
	if n.e == nil {
		return 0
	}
	return n.e.score
}

func (n Node) At(key Key) Node {
	if n.e == nil {
		return Node{}
	}
	return Node{e: n.e.find(key)}
}

// String formats the score subtree with two-space indentation per level.
func (n Node) String() string {
	if n.e == nil {
		return ""
	}
	var b strings.Builder
	n.e.write(&b, "")
	return b.String()
}

// Leaf constructs an atomic [0, 1] node, clamping out-of-range scores and mapping NaN to 0.
func Leaf(key Key, score float64) Node {
	return Node{e: &entry{key: key, score: clamp01(score)}}
}

// Min selects the weakest child with zero compensation.
func Min(key Key, children ...Node) Node {
	if len(children) == 0 {
		return branch(key, 0, nil)
	}
	lowest := children[0].Score()
	for _, child := range children[1:] {
		lowest = min(lowest, child.Score())
	}
	return branch(key, lowest, children)
}

// Harmonic computes the equal-weight harmonic mean for bottleneck pairs.
func Harmonic(key Key, children ...Node) Node {
	return WeightedHarmonic(key, uniform(children)...)
}

// WeightedHarmonic computes the weighted harmonic mean with positive weights normalized to 1.
// Non-positive or non-finite weights drop out.
func WeightedHarmonic(key Key, children ...Weighted) Node {
	nodes := unwrapNodes(children)
	terms := activeTerms(children)
	if len(terms) == 0 {
		return branch(key, 0, nodes)
	}
	return branch(key, harmonicTerms(terms), nodes)
}

// Geometric computes the equal-weight geometric mean for proportional trade-offs.
func Geometric(key Key, children ...Node) Node {
	return WeightedGeometric(key, uniform(children)...)
}

// WeightedGeometric computes the weighted geometric mean with positive weights normalized to 1.
// Non-positive or non-finite weights drop out.
func WeightedGeometric(key Key, children ...Weighted) Node {
	nodes := unwrapNodes(children)
	terms := activeTerms(children)
	if len(terms) == 0 {
		return branch(key, 0, nodes)
	}
	return branch(key, geometricTerms(terms), nodes)
}

type term struct {
	score  float64
	weight float64
}

func uniform(children []Node) []Weighted {
	weighted := make([]Weighted, len(children))
	for i, child := range children {
		weighted[i] = Weighted{Node: child, Weight: 1}
	}
	return weighted
}

func unwrapNodes(children []Weighted) []Node {
	nodes := make([]Node, len(children))
	for i, child := range children {
		nodes[i] = child.Node
	}
	return nodes
}

func activeTerms(children []Weighted) []term {
	var total float64
	var terms []term
	for _, child := range children {
		if child.Weight > 0 && !math.IsInf(child.Weight, 1) {
			total += child.Weight
			terms = append(terms, term{score: child.Node.Score(), weight: child.Weight})
		}
	}
	for i := range terms {
		terms[i].weight /= total
	}
	return terms
}

func harmonicTerms(terms []term) float64 {
	var reciprocal float64
	for _, t := range terms {
		reciprocal += t.weight / t.score
	}
	return clamp01(1 / reciprocal)
}

func geometricTerms(terms []term) float64 {
	var logSum float64
	for _, t := range terms {
		logSum += t.weight * math.Log(t.score)
	}
	return clamp01(math.Exp(logSum))
}

func branch(key Key, score float64, children []Node) Node {
	var entries []entry
	for _, child := range children {
		if child.e != nil {
			entries = append(entries, *child.e)
		}
	}
	return Node{e: &entry{key: key, score: score, children: entries}}
}

func (e *entry) find(key Key) *entry {
	if e.key == key {
		return e
	}
	for i := range e.children {
		if found := e.children[i].find(key); found != nil {
			return found
		}
	}
	return nil
}

func (e *entry) write(out *strings.Builder, indent string) {
	fmt.Fprintf(out, "%s%s: %.4f\n", indent, e.key, e.score)
	next := indent + "  "
	for i := range e.children {
		e.children[i].write(out, next)
	}
}

func clamp01(score float64) float64 {
	if math.IsNaN(score) || score <= 0 {
		return 0
	}
	return min(score, 1)
}
