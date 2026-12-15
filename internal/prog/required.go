package prog

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/charset"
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

// onlyRune podaje znak, gdy zbiór ma dokładnie jeden i wolno go szukać jako ciągu bajtów. U+FFFD nie wolno:
// tak czytamy też każdy bajt, który nie jest poprawnym UTF-8, więc w tekście może nie być jego trzech bajtów.
func onlyRune(set charset.Set) (rune, bool) {
	if len(set) != 1 || set[0].Lo != set[0].Hi || set[0].Lo == utf8.RuneError || !utf8.ValidRune(set[0].Lo) {
		return 0, false
	}
	return set[0].Lo, true
}

// need to wynik dla poddrzewa: gdy pasuje ono do dokładnie jednego napisu nie dłuższego niż maxRequiredLen,
// to ten napis (exact), a w przeciwnym razie zbiór napisów wymaganych.
type need struct {
	exact bool
	text  string
	set   reqSet
}

func (n *need) all() reqSet {
	if n.exact {
		var s reqSet
		s.add(n.text)
		return s
	}
	return n.set
}

// required liczy napisy, bez których poddrzewo nie ma dopasowania. Wynik może być niepełny (zbiór jest mały),
// nigdy za duży. Każdy węzeł odwiedza raz. Drzewo ma już sprawdzoną głębokość (analyze).
func required(n *syntax.Node) need {
	switch n.Op {
	case syntax.OpEmpty:
		return need{exact: true}
	case syntax.OpChar:
		if r, ok := onlyRune(n.Set); ok {
			return need{exact: true, text: string(r)}
		}
	case syntax.OpGroup:
		return required(n.Sub[0])
	case syntax.OpConcat:
		// Sąsiednie poddrzewa o jednym napisie dają razem jeden napis wymagany.
		var buf [maxRequiredLen]byte
		run, whole := buf[:0], true
		var s reqSet
		for _, sub := range n.Sub {
			t := required(sub)
			if !t.exact {
				s.add(string(run))
				run, whole = run[:0], false
				s.addAll(t.set)
				continue
			}
			if len(run)+len(t.text) > maxRequiredLen {
				s.add(string(run))
				run, whole = run[:0], false
			}
			run = append(run, t.text...)
		}
		if whole {
			return need{exact: true, text: string(run)}
		}
		s.add(string(run))
		return need{set: s}
	case syntax.OpAlternate:
		t := required(n.Sub[0])
		s := t.all()
		for _, sub := range n.Sub[1:] {
			if s.n == 0 {
				break
			}
			t := required(sub)
			s = common(s, t.all())
		}
		return need{set: s}
	case syntax.OpRepeat:
		if n.Min == 0 {
			return need{exact: n.Max == 0}
		}
		t := required(n.Sub[0])
		if t.exact && n.Min == n.Max && len(t.text)*n.Min <= maxRequiredLen {
			return need{exact: true, text: strings.Repeat(t.text, n.Min)}
		}
		return need{set: t.all()}
	}
	return need{}
}

// common zostawia to, co wymagają obie gałęzie: cały napis albo te jego znaki, które druga gałąź też ma
// w napisie wymaganym.
func common(s, t reqSet) reqSet {
	var both reqSet
	for _, x := range s.s[:s.n] {
		if slices.Contains(t.s[:t.n], x) {
			both.add(x)
			continue
		}
		for i, r := range x {
			for _, y := range t.s[:t.n] {
				if strings.ContainsRune(y, r) {
					both.add(x[i : i+utf8.RuneLen(r)])
					break
				}
			}
		}
	}
	return both
}

// requiredStrings podaje napisy wymagane, od najlepszego (better).
func requiredStrings(root *syntax.Node) []string {
	t := required(root)
	s := t.all()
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
