package merit

import (
	"fmt"
	"math"
	"strings"
)

// Delta compares two evaluated score trees node by node. The zero value formats as "".
type Delta struct {
	before Node
	after  Node
}

// Diff compares before and after across matching tree nodes, formatting score deltas,
// [0, 1] movement vectors, weight transitions, and structural edits.
// Returns the zero Delta when both nodes are the zero Node.
func Diff(before, after Node) Delta {
	return Delta{before: before, after: after}
}

// String formats the node-by-node score comparison tree, or "" when both trees are zero Nodes.
func (d Delta) String() string {
	if d.before.e == nil && d.after.e == nil {
		return ""
	}
	var out strings.Builder
	writeDiffRoot(&out, d.before.e, d.after.e)
	return out.String()
}

const (
	diffCells   = 16
	droppedDiff = "▕╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌▏"
)

func writeDiffRoot(out *strings.Builder, a, b *entry) {
	writeDiffGutter(out, entryScore(a), true, entryScore(b), true)
	writeTokens(out, pairedLabel(a, b))
	out.WriteByte('\n')
	writeDiffChildren(out, a, false, b, false, "")
}

type edgePair struct {
	a *edge
	b *edge
}

func writeDiffChildren(out *strings.Builder, a *entry, dropA bool, b *entry, dropB bool, prefix string) {
	var aEdges, bEdges []edge
	if a != nil {
		aEdges = a.children
	}
	if b != nil {
		bEdges = b.children
	}
	pairs := pairEdges(aEdges, bEdges)
	for i, p := range pairs {
		connector, nextPrefix := "├─", prefix+"│  "
		if i == len(pairs)-1 {
			connector, nextPrefix = "└─", prefix+"   "
		}

		var (
			nodeA    *entry
			nodeB    *entry
			aDropped = true
			bDropped = true
			aActive  bool
			bActive  bool
			scoreA   float64
			scoreB   float64
		)
		if p.a != nil {
			nodeA = p.a.node
			aDropped = dropA || p.a.kind == weightDropped
			aActive = !aDropped
			scoreA = entryScore(nodeA)
		}
		if p.b != nil {
			nodeB = p.b.node
			bDropped = dropB || p.b.kind == weightDropped
			bActive = !bDropped
			scoreB = entryScore(nodeB)
		}

		writeDiffGutter(out, scoreA, aActive, scoreB, bActive)
		out.WriteByte(' ')
		out.WriteString(prefix)
		out.WriteString(connector)
		writePairedEdgeParts(out, p.a, p.b)
		out.WriteByte('\n')

		writeDiffChildren(out, nodeA, aDropped, nodeB, bDropped, nextPrefix)
	}
}

func pairEdges(aEdges, bEdges []edge) []edgePair {
	usedB := make([]bool, len(bEdges))
	pairs := make([]edgePair, 0, max(len(aEdges), len(bEdges)))

	for i := range aEdges {
		ca := &aEdges[i]
		match := findEdge(bEdges, usedB, ca.node, ca.kind == weightDropped, true)
		if match < 0 {
			match = findEdge(bEdges, usedB, ca.node, false, false)
		}
		if match >= 0 {
			usedB[match] = true
			pairs = append(pairs, edgePair{a: ca, b: &bEdges[match]})
			continue
		}
		pairs = append(pairs, edgePair{a: ca})
	}

	for j := range bEdges {
		if !usedB[j] {
			pairs = append(pairs, edgePair{b: &bEdges[j]})
		}
	}
	return pairs
}

func findEdge(edges []edge, used []bool, target *entry, dropped bool, matchDropped bool) int {
	for j := range edges {
		if used[j] || !sameEdgeKey(target, edges[j].node) {
			continue
		}
		if matchDropped && (edges[j].kind == weightDropped) != dropped {
			continue
		}
		return j
	}
	return -1
}

func sameEdgeKey(a, b *entry) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	return a == nil || a.name == b.name
}

func writePairedEdgeParts(out *strings.Builder, a, b *edge) {
	if a == nil {
		writeEdgeParts(out, b)
		return
	}
	if b == nil {
		writeEdgeParts(out, a)
		return
	}

	label := pairedLabel(a.node, b.node)
	switch {
	case a.kind == weightNone && b.kind == weightNone:
		writeTokens(out, label)
	case a.kind == weightDropped && b.kind == weightDropped:
		writeTokens(out, label, "(dropped)")
	case a.kind == weightActive && b.kind == weightActive:
		wA, wB := formatWeight(a.weight), formatWeight(b.weight)
		if wA != wB {
			wA = strings.TrimSpace(wA) + " → " + strings.TrimSpace(wB)
		}
		writeTokens(out, wA, label)
	default:
		writeTokens(out, edgeKindToken(a)+" → "+edgeKindToken(b), label)
	}
}

func edgeKindToken(e *edge) string {
	switch e.kind {
	case weightActive:
		return strings.TrimSpace(formatWeight(e.weight))
	case weightDropped:
		return "dropped"
	default:
		return "unweighted"
	}
}

func pairedLabel(a, b *entry) string {
	if a != nil && b != nil && a.op != opLeaf && b.op != opLeaf && a.name == b.name && a.op != b.op {
		if a.name == "" {
			return fmt.Sprintf("(%s → %s)", a.op, b.op)
		}
		return fmt.Sprintf("%s (%s → %s)", a.name, a.op, b.op)
	}
	la, lb := entryLabel(a), entryLabel(b)
	if la == lb {
		return la
	}
	if la == "" {
		la = "<unnamed>"
	}
	if lb == "" {
		lb = "<unnamed>"
	}
	return la + " → " + lb
}

func writeDiffGutter(out *strings.Builder, a float64, aActive bool, b float64, bActive bool) {
	writeDeltaNum(out, a, aActive, b, bActive)
	out.WriteByte(' ')
	writeDiffTrack(out, a, aActive, b, bActive)
	out.WriteByte(' ')
	writeOptScore(out, a, aActive)
	out.WriteString(" → ")
	writeOptScore(out, b, bActive)
}

func writeDeltaNum(out *strings.Builder, a float64, aActive bool, b float64, bActive bool) {
	if !aActive || !bActive {
		out.WriteString("   --  ")
		return
	}
	switch {
	case a == b:
		out.WriteString("±0.0000")
	case b > a:
		fmt.Fprintf(out, "+%.4f", b-a)
	default:
		fmt.Fprintf(out, "-%.4f", a-b)
	}
}

func writeOptScore(out *strings.Builder, score float64, active bool) {
	if !active {
		out.WriteString("  --  ")
		return
	}
	fmt.Fprintf(out, "%.4f", score)
}

func writeDiffTrack(out *strings.Builder, a float64, aActive bool, b float64, bActive bool) {
	if !bActive {
		out.WriteString(droppedDiff)
		return
	}
	var cells [diffCells]rune
	for i := range cells {
		cells[i] = '·'
	}
	cb := diffCell(b)
	if !aActive {
		cells[cb] = '●'
	} else {
		ca := diffCell(a)
		switch {
		case a == b:
			cells[ca] = '●'
		case b > a:
			cells[ca] = '○'
			for i := ca + 1; i < cb; i++ {
				cells[i] = '─'
			}
			cells[cb] = '►'
		default:
			cells[ca] = '○'
			for i := cb + 1; i < ca; i++ {
				cells[i] = '─'
			}
			cells[cb] = '◄'
		}
	}

	out.WriteRune('▕')
	for _, r := range cells {
		out.WriteRune(r)
	}
	out.WriteRune('▏')
}

func diffCell(score float64) int {
	// Reserve outer cells 0 and diffCells-1 for exact 0 and 1.
	switch {
	case score <= 0:
		return 0
	case score >= 1:
		return diffCells - 1
	default:
		return max(1, min(diffCells-2, int(math.Round(score*float64(diffCells-1)))))
	}
}
