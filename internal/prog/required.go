package prog

import (
	"github.com/polestorm/goregexgo/internal/syntax"
)

// maxRequired to największa liczba znaków wymaganych, jakie program pamięta.
const maxRequired = 3

// reqSet to mały zbiór znaków, które występują w każdym dopasowaniu poddrzewa.
type reqSet struct {
	n int
	r [maxRequired]rune
}

// rarity porządkuje znaki od tych, których w zwykłym tekście jest najmniej: nieobecność takiego znaku
// rozstrzyga najwięcej napisów, a szukanie go kończy się najpóźniej tam, gdzie i tak trzeba by dojść.
func rarity(r rune) int {
	switch {
	case r >= 128:
		return 0
	case r == ' ':
		return 4
	case r >= 'a' && r <= 'z':
		return 3
	case (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
		return 2
	}
	return 1
}

func (s *reqSet) has(r rune) bool {
	for _, x := range s.r[:s.n] {
		if x == r {
			return true
		}
	}
	return false
}

// add dopisuje znak; gdy zbiór jest pełny, zostają znaki najrzadsze.
func (s *reqSet) add(r rune) {
	if s.has(r) {
		return
	}
	if s.n < maxRequired {
		s.r[s.n] = r
		s.n++
		return
	}
	worst := 0
	for i := 1; i < s.n; i++ {
		if rarity(s.r[i]) > rarity(s.r[worst]) {
			worst = i
		}
	}
	if rarity(r) < rarity(s.r[worst]) {
		s.r[worst] = r
	}
}

// required liczy znaki, bez których poddrzewo nie ma dopasowania. Wynik może być niepełny (zbiór jest mały),
// nigdy za duży. Drzewo ma już sprawdzoną głębokość (analyze).
func required(n *syntax.Node) reqSet {
	var s reqSet
	switch n.Op {
	case syntax.OpChar:
		if len(n.Set) == 1 && n.Set[0].Lo == n.Set[0].Hi {
			s.add(n.Set[0].Lo)
		}
	case syntax.OpConcat:
		for _, sub := range n.Sub {
			t := required(sub)
			for _, r := range t.r[:t.n] {
				s.add(r)
			}
		}
	case syntax.OpAlternate:
		s = required(n.Sub[0])
		for _, sub := range n.Sub[1:] {
			if s.n == 0 {
				break
			}
			t := required(sub)
			var both reqSet
			for _, r := range s.r[:s.n] {
				if t.has(r) {
					both.add(r)
				}
			}
			s = both
		}
	case syntax.OpGroup:
		s = required(n.Sub[0])
	case syntax.OpRepeat:
		if n.Min >= 1 {
			s = required(n.Sub[0])
		}
	}
	return s
}

// requiredStrings podaje znaki wymagane jako napisy UTF-8, od najrzadszego.
func requiredStrings(root *syntax.Node) []string {
	s := required(root)
	if s.n == 0 {
		return nil
	}
	out := make([]string, 0, s.n)
	for rank := 0; rank <= 4; rank++ {
		for _, r := range s.r[:s.n] {
			if rarity(r) == rank {
				out = append(out, string(r))
			}
		}
	}
	return out
}
