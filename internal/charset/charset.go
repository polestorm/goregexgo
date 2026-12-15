// Package charset trzyma zbiory znaków jako posortowane przedziały kodów. Rdzeń silnika dostaje klasy znaków
// wyłącznie w tej postaci: znaczenie klasy (kategoria Unicode, \i, odejmowanie, warianty wielkości liter)
// rozstrzyga parser odmiany, zanim zbuduje drzewo.
//
// Przeniesione z goxpath3go (internal/xregex/rangeset.go, commit c325490), tam z goxsdgo; patrz
// docs/provenance.md.
package charset

import (
	"cmp"
	"slices"
	"unicode/utf8"
)

// Range to domknięty przedział kodów znaków.
type Range struct{ Lo, Hi rune }

// Set to zbiór znaków: przedziały posortowane, rozłączne i niesąsiadujące. Taką postać daje Normalize
// i zachowują ją pozostałe działania; zbioru nie zmieniamy w miejscu po przekazaniu go dalej.
type Set []Range

// Of buduje zbiór z pojedynczych znaków.
func Of(chars ...rune) Set {
	s := make(Set, len(chars))
	for i, c := range chars {
		s[i] = Range{c, c}
	}
	return s.Normalize()
}

// Normalize sortuje przedziały i skleja nachodzące na siebie oraz sąsiednie. Zmienia s w miejscu.
func (s Set) Normalize() Set {
	if len(s) == 0 {
		return nil
	}
	slices.SortFunc(s, func(a, b Range) int { return cmp.Compare(a.Lo, b.Lo) })
	out := s[:1]
	for _, r := range s[1:] {
		last := &out[len(out)-1]
		if r.Lo <= last.Hi+1 {
			if r.Hi > last.Hi {
				last.Hi = r.Hi
			}
			continue
		}
		out = append(out, r)
	}
	return out
}

// IsNormal mówi, czy s ma postać, jakiej wymaga rdzeń: przedziały niepuste, w zakresie kodów Unicode, rosnące,
// rozłączne i niesąsiadujące.
func (s Set) IsNormal() bool {
	for i, r := range s {
		if r.Lo < 0 || r.Hi > utf8.MaxRune || r.Lo > r.Hi {
			return false
		}
		if i > 0 && r.Lo <= s[i-1].Hi+1 {
			return false
		}
	}
	return true
}

// Union zwraca sumę zbiorów.
func (s Set) Union(t Set) Set {
	u := make(Set, 0, len(s)+len(t))
	u = append(u, s...)
	u = append(u, t...)
	return u.Normalize()
}

// Intersect zwraca część wspólną zbiorów.
func (s Set) Intersect(t Set) Set {
	var out Set
	i, j := 0, 0
	for i < len(s) && j < len(t) {
		lo, hi := max(s[i].Lo, t[j].Lo), min(s[i].Hi, t[j].Hi)
		if lo <= hi {
			out = append(out, Range{lo, hi})
		}
		if s[i].Hi < t[j].Hi {
			i++
		} else {
			j++
		}
	}
	return out
}

// Invert zwraca dopełnienie s w całej przestrzeni kodów [0, utf8.MaxRune].
func (s Set) Invert() Set {
	var gaps Set
	next := rune(0)
	for _, r := range s {
		if r.Lo > next {
			gaps = append(gaps, Range{next, r.Lo - 1})
		}
		next = r.Hi + 1
	}
	if next <= utf8.MaxRune {
		gaps = append(gaps, Range{next, utf8.MaxRune})
	}
	return gaps
}

// Subtract zwraca znaki z s, których nie ma w t.
func (s Set) Subtract(t Set) Set { return s.Intersect(t.Invert()) }

// Contains mówi, czy c należy do zbioru.
func (s Set) Contains(c rune) bool {
	lo, hi := 0, len(s)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if s[mid].Hi < c {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo < len(s) && s[lo].Lo <= c
}
