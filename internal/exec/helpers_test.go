package exec

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/polestorm/goregexgo/internal/charset"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Pomocnicze skróty do budowania drzew w testach.
func lit(s string) *syntax.Node {
	var sub []*syntax.Node
	for _, c := range s {
		sub = append(sub, syntax.Char(charset.Of(c)))
	}
	if len(sub) == 1 {
		return sub[0]
	}
	return syntax.Concat(sub...)
}

func set(ranges ...rune) *syntax.Node {
	var s charset.Set
	for i := 0; i < len(ranges); i += 2 {
		s = append(s, charset.Range{Lo: ranges[i], Hi: ranges[i+1]})
	}
	return syntax.Char(s.Normalize())
}

var (
	cat   = syntax.Concat
	alt   = syntax.Alternate
	group = syntax.Group
	any   = syntax.Char(charset.Set{{Lo: 0, Hi: 0x10FFFF}})
	empty = &syntax.Node{Op: syntax.OpEmpty}
	bot   = &syntax.Node{Op: syntax.OpBeginText}
	eot   = &syntax.Node{Op: syntax.OpEndText}
	bol   = &syntax.Node{Op: syntax.OpBeginLine}
	eol   = &syntax.Node{Op: syntax.OpEndLine}
)

func rep(sub *syntax.Node, min, max int) *syntax.Node  { return syntax.Repeat(sub, min, max, false) }
func lazy(sub *syntax.Node, min, max int) *syntax.Node { return syntax.Repeat(sub, min, max, true) }
func star(sub *syntax.Node) *syntax.Node               { return rep(sub, 0, syntax.Unbounded) }
func plus(sub *syntax.Node) *syntax.Node               { return rep(sub, 1, syntax.Unbounded) }
func opt(sub *syntax.Node) *syntax.Node                { return rep(sub, 0, 1) }

// re2 zapisuje drzewo w składni pakietu regexp, który jest w testach wyrocznią. Kotwica OpBeginLine nie ma
// tam dokładnego odpowiednika: (?m:^) pasuje także po znaku nowego wiersza kończącym napis, więc testy
// różnicowe nie kończą napisu znakiem nowego wiersza, gdy drzewo ma tę kotwicę.
func re2(n *syntax.Node) string {
	var b strings.Builder
	writeRE2(&b, n)
	return b.String()
}

func writeRE2(b *strings.Builder, n *syntax.Node) {
	switch n.Op {
	case syntax.OpEmpty:
		b.WriteString("(?:)")
	case syntax.OpChar:
		if len(n.Set) == 0 {
			b.WriteString(`[^\x{0}-\x{10FFFF}]`)
			return
		}
		b.WriteString("[")
		for _, r := range n.Set {
			fmt.Fprintf(b, `\x{%X}-\x{%X}`, r.Lo, r.Hi)
		}
		b.WriteString("]")
	case syntax.OpConcat:
		b.WriteString("(?:")
		for _, sub := range n.Sub {
			writeRE2(b, sub)
		}
		b.WriteString(")")
	case syntax.OpAlternate:
		b.WriteString("(?:")
		for i, sub := range n.Sub {
			if i > 0 {
				b.WriteString("|")
			}
			writeRE2(b, sub)
		}
		b.WriteString(")")
	case syntax.OpRepeat:
		b.WriteString("(?:")
		writeRE2(b, n.Sub[0])
		b.WriteString(")")
		switch {
		case n.Min == 0 && n.Max == syntax.Unbounded:
			b.WriteString("*")
		case n.Min == 1 && n.Max == syntax.Unbounded:
			b.WriteString("+")
		case n.Min == 0 && n.Max == 1:
			b.WriteString("?")
		case n.Max == syntax.Unbounded:
			fmt.Fprintf(b, "{%d,}", n.Min)
		default:
			fmt.Fprintf(b, "{%d,%d}", n.Min, n.Max)
		}
		if n.Lazy {
			b.WriteString("?")
		}
	case syntax.OpGroup:
		b.WriteString("(")
		writeRE2(b, n.Sub[0])
		b.WriteString(")")
	case syntax.OpBeginText:
		b.WriteString(`\A`)
	case syntax.OpEndText:
		b.WriteString(`\z`)
	case syntax.OpBeginLine:
		b.WriteString(`(?m:^)`)
	case syntax.OpEndLine:
		b.WriteString(`(?m:$)`)
	}
}

// traits opisuje własności drzewa, od których zależy, co wolno porównywać z wyrocznią.
type traits struct {
	beginLine bool
	// emptyLoop: jest licznik, którego ciało pasuje do napisu pustego. Dla takich wyrażeń pozycje grup
	// i wybór między dopasowaniami są w F&O zależne od implementacji (5.6.1.3) i różnią się od pakietu regexp.
	emptyLoop bool
}

func nullable(n *syntax.Node) bool {
	switch n.Op {
	case syntax.OpChar:
		return false
	case syntax.OpConcat:
		for _, sub := range n.Sub {
			if !nullable(sub) {
				return false
			}
		}
		return true
	case syntax.OpAlternate:
		for _, sub := range n.Sub {
			if nullable(sub) {
				return true
			}
		}
		return false
	case syntax.OpRepeat:
		return n.Min == 0 || nullable(n.Sub[0])
	case syntax.OpGroup:
		return nullable(n.Sub[0])
	}
	return true
}

func (tr *traits) scan(n *syntax.Node) {
	if n.Op == syntax.OpBeginLine {
		tr.beginLine = true
	}
	if n.Op == syntax.OpRepeat && nullable(n.Sub[0]) {
		tr.emptyLoop = true
	}
	for _, sub := range n.Sub {
		tr.scan(sub)
	}
}

// generator buduje losowe drzewa nad małym alfabetem. Ten sam zarodek daje te same drzewa.
type generator struct {
	rnd      source
	groups   int
	maxCount int
	// refs: drzewa mają odwołania wsteczne (także do grupy jeszcze otwartej albo takiej, która nie weźmie
	// udziału w dopasowaniu), a napisy wielkie litery.
	refs bool
}

// source podaje kolejne wybory generatora: losowe w teście różnicowym, z bajtów wejścia w fuzzerze.
type source interface{ Intn(n int) int }

var _ source = (*rand.Rand)(nil)

// byteSource czyta wybory z bajtów; po ich wyczerpaniu podaje zera, więc drzewo kończy się liśćmi.
type byteSource struct{ data []byte }

func (b *byteSource) Intn(n int) int {
	if len(b.data) == 0 {
		return 0
	}
	v := int(b.data[0])
	b.data = b.data[1:]
	return v % n
}

var alphabet = []rune{'a', 'b', 'c', '\n', 'é', '😀'}

func (g *generator) node(depth int) *syntax.Node {
	k := g.rnd.Intn(20)
	if depth <= 0 && k >= 8 {
		k = g.rnd.Intn(8)
	}
	switch {
	case k < 4:
		return syntax.Char(charset.Of(alphabet[g.rnd.Intn(len(alphabet))]))
	case k < 6:
		var s charset.Set
		for range 1 + g.rnd.Intn(3) {
			c := alphabet[g.rnd.Intn(len(alphabet))]
			s = append(s, charset.Range{Lo: c, Hi: c + rune(g.rnd.Intn(2))})
		}
		s = s.Normalize()
		if g.rnd.Intn(4) == 0 {
			s = s.Invert()
		}
		return syntax.Char(s)
	case k == 6:
		return &syntax.Node{Op: syntax.OpEmpty}
	case k == 7:
		if g.refs && g.groups > 0 && g.rnd.Intn(2) == 0 {
			return &syntax.Node{Op: syntax.OpBackref, Index: 1 + g.rnd.Intn(g.groups), Fold: g.rnd.Intn(3) == 0}
		}
		return &syntax.Node{Op: []syntax.Op{syntax.OpBeginText, syntax.OpEndText, syntax.OpBeginLine, syntax.OpEndLine}[g.rnd.Intn(4)]}
	case k < 12:
		sub := make([]*syntax.Node, 2+g.rnd.Intn(3))
		for i := range sub {
			sub[i] = g.node(depth - 1)
		}
		return syntax.Concat(sub...)
	case k < 15:
		sub := make([]*syntax.Node, 2+g.rnd.Intn(2))
		for i := range sub {
			sub[i] = g.node(depth - 1)
		}
		return syntax.Alternate(sub...)
	case k < 18:
		min, max := 0, syntax.Unbounded
		switch g.rnd.Intn(6) {
		case 0:
		case 1:
			min = 1
		case 2:
			max = 1
		case 3:
			min = g.rnd.Intn(g.maxCount + 1)
			max = min
		case 4:
			min = g.rnd.Intn(g.maxCount + 1)
			max = min + g.rnd.Intn(g.maxCount+1)
		case 5:
			min = g.rnd.Intn(g.maxCount + 1)
		}
		return syntax.Repeat(g.node(depth-1), min, max, g.rnd.Intn(3) == 0)
	default:
		g.groups++
		index := g.groups
		return syntax.Group(index, g.node(depth-1))
	}
}

func (g *generator) input() string {
	var b strings.Builder
	for range g.rnd.Intn(9) {
		c := alphabet[g.rnd.Intn(len(alphabet))]
		if g.refs && c < 'd' && c >= 'a' && g.rnd.Intn(4) == 0 {
			c -= 'a' - 'A'
		}
		b.WriteRune(c)
	}
	return b.String()
}
