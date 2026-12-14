package exec

import (
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/syntax"
	"github.com/polestorm/goregexgo/internal/unitab"
)

// Interpreter wzorcowy: dopasowanie zapisane wprost z definicji na drzewie wyrażenia, przez kontynuacje, bez
// programu i bez żadnego z torów. Próbuje możliwości w kolejności pierwszeństwa i oddaje pierwszą, która się
// powiedzie. Ma czas wykładniczy, więc służy tylko do krótkich napisów; po przekroczeniu limitu kroków
// przerywa (wynik „nie wiadomo”). Jest wyrocznią dla odwołań wstecznych, których pakiet regexp nie ma.
//
// Reguły pustych powtórzeń są te z ADR 0002: powtórzenie nieobowiązkowe, które niczego nie zużyło, odpada;
// obowiązkowe może być puste, a jeśli ciało pasuje do napisu pustego wszędzie, po jednym pustym powtórzeniu
// zostaje tylko wyjście z pętli. x? to zwykły wybór między ciałem a niczym.

type reference struct {
	s     string
	full  bool
	steps int
}

type refAbort struct{}

const refLimit = 200000

type cont func(pos int, caps []int) []int

func with(caps []int, i, v int) []int {
	c := append([]int(nil), caps...)
	c[i] = v
	return c
}

// freeNode: poddrzewo pasuje do napisu pustego na każdej pozycji (bez kotwic i odwołań).
func freeNode(n *syntax.Node) bool {
	switch n.Op {
	case syntax.OpEmpty:
		return true
	case syntax.OpConcat:
		for _, sub := range n.Sub {
			if !freeNode(sub) {
				return false
			}
		}
		return true
	case syntax.OpAlternate:
		for _, sub := range n.Sub {
			if freeNode(sub) {
				return true
			}
		}
		return false
	case syntax.OpRepeat:
		return n.Min == 0 || n.Max == 0 || freeNode(n.Sub[0])
	case syntax.OpGroup:
		return freeNode(n.Sub[0])
	}
	return false
}

func (r *reference) match(n *syntax.Node, pos int, caps []int, k cont) []int {
	if r.steps++; r.steps > refLimit {
		panic(refAbort{})
	}
	switch n.Op {
	case syntax.OpEmpty:
		return k(pos, caps)
	case syntax.OpChar:
		if pos >= len(r.s) {
			return nil
		}
		c, width := utf8.DecodeRuneInString(r.s[pos:])
		if !n.Set.Contains(c) {
			return nil
		}
		return k(pos+width, caps)
	case syntax.OpBeginText, syntax.OpEndText, syntax.OpBeginLine, syntax.OpEndLine:
		if !holds(n.Op, r.s, pos) {
			return nil
		}
		return k(pos, caps)
	case syntax.OpConcat:
		var seq func(i, pos int, caps []int) []int
		seq = func(i, pos int, caps []int) []int {
			if i == len(n.Sub) {
				return k(pos, caps)
			}
			return r.match(n.Sub[i], pos, caps, func(p int, c []int) []int { return seq(i+1, p, c) })
		}
		return seq(0, pos, caps)
	case syntax.OpAlternate:
		for _, sub := range n.Sub {
			if res := r.match(sub, pos, caps, k); res != nil {
				return res
			}
		}
		return nil
	case syntax.OpGroup:
		return r.match(n.Sub[0], pos, with(caps, 2*n.Index, pos), func(p int, c []int) []int {
			return k(p, with(c, 2*n.Index+1, p))
		})
	case syntax.OpBackref:
		lo, hi := caps[2*n.Index], caps[2*n.Index+1]
		if lo < 0 || hi < lo {
			return k(pos, caps)
		}
		for lo < hi {
			if pos >= len(r.s) {
				return nil
			}
			a, wa := utf8.DecodeRuneInString(r.s[lo:hi])
			c, wc := utf8.DecodeRuneInString(r.s[pos:])
			if a == utf8.RuneError && wa == 1 || !n.Fold {
				// bez flagi i oraz dla bajtów spoza UTF-8 liczy się równość bajtów
				if r.s[lo:lo+wa] != r.s[pos:min(pos+wa, len(r.s))] {
					return nil
				}
				wc = wa
			} else if a != c && !unitab.EqualFold(a, c) {
				return nil
			}
			lo, pos = lo+wa, pos+wc
		}
		return k(pos, caps)
	case syntax.OpRepeat:
		body := n.Sub[0]
		switch {
		case n.Max == 0:
			return k(pos, caps)
		case n.Min == 1 && n.Max == 1:
			return r.match(body, pos, caps, k)
		case n.Min == 0 && n.Max == 1:
			if n.Lazy {
				if res := k(pos, caps); res != nil {
					return res
				}
				return r.match(body, pos, caps, k)
			}
			if res := r.match(body, pos, caps, k); res != nil {
				return res
			}
			return k(pos, caps)
		}
		free := freeNode(body)
		const exit = -1
		var loop func(count, pos int, caps []int) []int
		loop = func(count, pos int, caps []int) []int {
			iterate := count != exit && (n.Max < 0 || count < n.Max)
			leave := count == exit || count >= n.Min
			again := func() []int {
				if !iterate {
					return nil
				}
				return r.match(body, pos, caps, func(p int, c []int) []int {
					next := count + 1
					if p == pos {
						switch {
						case count >= n.Min:
							return nil
						case free:
							next = exit
						}
					}
					return loop(next, p, c)
				})
			}
			out := func() []int {
				if !leave {
					return nil
				}
				return k(pos, caps)
			}
			if n.Lazy {
				if res := out(); res != nil {
					return res
				}
				return again()
			}
			if res := again(); res != nil {
				return res
			}
			return out()
		}
		return loop(0, pos, caps)
	}
	panic("reference: unknown node")
}

// refSearch szuka pierwszego dopasowania od pozycji from (albo dopasowuje cały napis). known mówi, czy
// interpreter zdążył w limicie kroków.
func refSearch(tree *syntax.Node, s string, from, groups int, full bool) (result []int, known bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(refAbort); !ok {
				panic(p)
			}
			result, known = nil, false
		}
	}()
	r := &reference{s: s, full: full}
	for start := from; ; {
		caps := make([]int, 2*(groups+1))
		for i := range caps {
			caps[i] = -1
		}
		caps[0] = start
		res := r.match(tree, start, caps, func(p int, c []int) []int {
			if full && p != len(s) {
				return nil
			}
			return with(c, 1, p)
		})
		if res != nil {
			return res, true
		}
		if full || start >= len(s) {
			return nil, true
		}
		_, width := utf8.DecodeRuneInString(s[start:])
		start += width
	}
}
