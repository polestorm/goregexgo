package prog

import (
	"strings"

	"github.com/polestorm/goregexgo/internal/syntax"
)

const (
	// maxRequired to największa liczba napisów wymaganych, jakie program pamięta.
	maxRequired = 3
	// maxRequiredLen to największa długość napisu wymaganego w bajtach; dłuższy ciąg znaków jest dzielony.
	maxRequiredLen = 64
)

// reqSet to mały zbiór napisów, z których każdy występuje w każdym dopasowaniu poddrzewa.
type reqSet struct {
	n int
	s [maxRequired]string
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

// rank to rzadkość napisu: rzadkość jego najrzadszego znaku.
func rank(s string) int {
	best := 4
	for _, r := range s {
		best = min(best, rarity(r))
	}
	return best
}

// better mówi, czy napis a lepiej nadaje się na wymagany niż b: ma rzadszy znak albo, przy równych, jest dłuższy.
func better(a, b string) bool {
	if ra, rb := rank(a), rank(b); ra != rb {
		return ra < rb
	}
	return len(a) > len(b)
}

// add dopisuje napis. Napis zawarty w już zapisanym nic nie dodaje, a zapisany, który zawiera się w nowym,
// ustępuje mu miejsca. Gdy zbiór jest pełny, zostają napisy lepsze (better).
func (s *reqSet) add(x string) {
	if x == "" {
		return
	}
	w := 0
	for _, y := range s.s[:s.n] {
		if strings.Contains(y, x) {
			return
		}
		if !strings.Contains(x, y) {
			s.s[w] = y
			w++
		}
	}
	s.n = w
	if s.n < maxRequired {
		s.s[s.n] = x
		s.n++
		return
	}
	worst := 0
	for i := 1; i < s.n; i++ {
		if !better(s.s[i], s.s[worst]) {
			worst = i
		}
	}
	if better(x, s.s[worst]) {
		s.s[worst] = x
	}
}

func (s *reqSet) addAll(t reqSet) {
	for _, x := range t.s[:t.n] {
		s.add(x)
	}
}

// literal podaje napis, gdy poddrzewo pasuje do dokładnie jednego napisu, nie dłuższego niż maxRequiredLen.
func literal(n *syntax.Node) (string, bool) {
	switch n.Op {
	case syntax.OpEmpty:
		return "", true
	case syntax.OpChar:
		if len(n.Set) == 1 && n.Set[0].Lo == n.Set[0].Hi {
			return string(n.Set[0].Lo), true
		}
	case syntax.OpGroup:
		return literal(n.Sub[0])
	case syntax.OpConcat:
		var b strings.Builder
		for _, sub := range n.Sub {
			x, ok := literal(sub)
			if !ok || b.Len()+len(x) > maxRequiredLen {
				return "", false
			}
			b.WriteString(x)
		}
		return b.String(), true
	case syntax.OpRepeat:
		if n.Min != n.Max {
			break
		}
		x, ok := literal(n.Sub[0])
		if !ok || len(x)*n.Min > maxRequiredLen {
			break
		}
		return strings.Repeat(x, n.Min), true
	}
	return "", false
}

// required liczy napisy, bez których poddrzewo nie ma dopasowania. Wynik może być niepełny (zbiór jest mały),
// nigdy za duży. Drzewo ma już sprawdzoną głębokość (analyze).
func required(n *syntax.Node) reqSet {
	var s reqSet
	if x, ok := literal(n); ok {
		s.add(x)
		return s
	}
	switch n.Op {
	case syntax.OpConcat:
		// Sąsiednie poddrzewa o jednym napisie dają razem jeden napis wymagany.
		var run strings.Builder
		for _, sub := range n.Sub {
			x, ok := literal(sub)
			if !ok {
				s.add(run.String())
				run.Reset()
				s.addAll(required(sub))
				continue
			}
			if run.Len()+len(x) > maxRequiredLen {
				s.add(run.String())
				run.Reset()
			}
			run.WriteString(x)
		}
		s.add(run.String())
	case syntax.OpAlternate:
		s = required(n.Sub[0])
		for _, sub := range n.Sub[1:] {
			if s.n == 0 {
				break
			}
			t := required(sub)
			var both reqSet
			for _, x := range s.s[:s.n] {
				// Wspólny jest cały napis albo te jego znaki, które druga gałąź też ma w napisie wymaganym.
				whole := false
				for _, y := range t.s[:t.n] {
					whole = whole || x == y
				}
				if whole {
					both.add(x)
					continue
				}
				for _, r := range x {
					for _, y := range t.s[:t.n] {
						if strings.ContainsRune(y, r) {
							both.add(string(r))
							break
						}
					}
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

// requiredStrings podaje napisy wymagane, od najlepszego (better).
func requiredStrings(root *syntax.Node) []string {
	s := required(root)
	if s.n == 0 {
		return nil
	}
	out := make([]string, 0, s.n)
	for range s.n {
		best := -1
		for i, x := range s.s[:s.n] {
			if x != "" && (best < 0 || better(x, s.s[best])) {
				best = i
			}
		}
		out = append(out, s.s[best])
		s.s[best] = ""
	}
	return out
}
