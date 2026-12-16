package exec

import (
	"fmt"
	"math"
	"math/bits"
	"slices"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Ten plik to przebieg wstecz dla FindAll (ADR 0010 i 0011). Automat z tablicą przejść czyta napis od końca. Jego
// stan na pozycji p to zbiór instrukcji znaku programu, z których wątek stojący na p może jeszcze dojść do
// dopasowania (jądro stanu; kontekst mówi, co jest za p). Przejście dla znaku przed p liczy, które instrukcje
// znaku przyjmują ten znak i z domknięcia za nim trafiają w ten zbiór albo w dopasowanie, oraz czy domknięcie
// startu na p tam trafia, czyli czy od p zaczyna się dopasowanie.
//
// Przebieg zaznacza początki dopasowań w mapie bitowej i zapisuje numer stanu dla każdej pozycji. FindAll
// szuka potem tylko od zaznaczonych pozycji, a tor z pozycjami nie dopisuje wątku, którego instrukcji nie ma
// w stanie jego pozycji: taki wątek nie dojdzie do dopasowania. Każdy żywy wątek może więc jeszcze dojść do
// dopasowania, szukanie kończy się zaraz za dopasowaniem, które oddaje, i całe FindAll jest liniowe.
//
// Numery stanów muszą być stałe przez cały przebieg, więc tablice nie są w nim opróżniane: gdy przekroczą
// pamięć, przebieg jest porzucany, a FindAll idzie dawnym torem.

// maxMarked to najdłuższy napis, dla którego FindAll robi przebieg wstecz: mapa ma wtedy najwyżej 128 KiB,
// a numery stanów 2 MiB albo, przy 65 536 stanach i więcej, 4 MiB. Pamięć dopasowania nie zależy więc od
// długości napisu (SAFE-002).
const maxMarked = 1 << 20

// keepIDs to największa tablica numerów stanów (w bajtach), którą maszyna zachowuje po wywołaniu; większą
// zwalnia, żeby pula maszyn nie trzymała megabajtów bez potrzeby.
const keepIDs = 64 << 10

// startMarks robi przebieg wstecz i podaje mapę pozycji, od których zaczyna się dopasowanie, albo nil, gdy
// FindAll ma szukać dawnym torem: program ma tablicę jednego wątku (ADR 0008), liczniki w stanie wątku albo
// nie ma klas znaków, napis jest za długi, albo przebieg przekroczył budżet, limit stanów lub pamięć tablic.
// Kroki porzuconego przebiegu się nie liczą, więc wynik, kroki i błędy są wtedy takie jak bez niego.
func (m *Machine) startMarks(s string) []uint64 {
	p := m.p
	if m.noBack || len(s) > maxMarked || m.dfa == nil || p.Counters > 0 || m.singleTable(false) != nil {
		return nil
	}
	if m.back == nil {
		b := &Machine{p: p, seen: make([]uint32, len(p.Insts)), maxStates: m.maxStates, dfa: newDFA(p, true)}
		b.dfa.good = make([]uint8, len(p.Insts))
		for pc := range p.Insts {
			if p.Insts[pc].Op == prog.InstChar {
				b.dfa.chars = append(b.dfa.chars, int32(pc))
			}
		}
		m.back = b
	}
	n := len(s)>>6 + 1
	if cap(m.marks) < n {
		m.marks = make([]uint64, n, max(n, 2*cap(m.marks)))
	}
	marks := m.marks[:n]
	clear(marks)
	b := m.back
	b.steps, b.stepLimit = m.steps, m.stepLimit
	if err := b.runBack(s, marks); err != nil {
		return nil
	}
	m.steps = b.steps
	return marks
}

// releaseIDs zwalnia duże tablice numerów stanów po FindAll.
func (m *Machine) releaseIDs() {
	if b := m.back; b != nil {
		if 2*cap(b.ids16) > keepIDs {
			b.ids16 = nil
		}
		if 4*cap(b.ids32) > keepIDs {
			b.ids32 = nil
		}
	}
}

// nextMark podaje najmniejszą zaznaczoną pozycję nie mniejszą niż pos albo -1.
func nextMark(marks []uint64, pos int) int {
	i := pos >> 6
	w := marks[i] &^ (1<<(pos&63) - 1)
	for {
		if w != 0 {
			return i<<6 + bits.TrailingZeros64(w)
		}
		i++
		if i == len(marks) {
			return -1
		}
		w = marks[i]
	}
}

// alive mówi, czy wątek stojący na instrukcji znaku pc na pozycji pos może dojść do dopasowania. Metoda
// maszyny przebiegu wstecz, po runBack na tym samym napisie.
func (m *Machine) alive(pc int32, pos int) bool {
	var ord int
	if m.wide {
		ord = int(m.ids32[pos])
	} else {
		ord = int(m.ids16[pos])
	}
	d := m.dfa
	_, ok := slices.BinarySearch(d.arena[d.off[ord]:d.off[ord+1]], pc)
	return ok
}

// backHolds sprawdza kotwicę na pozycji p przy czytaniu wstecz. Kontekst stanu mówi, co jest za p (ctxStart:
// p to koniec napisu; ctxAfter: za p jest #xA), a klasa przejścia, co jest przed p (eof: p to początek
// napisu; nl: przed p jest #xA). Znaczenie kotwic jak w syntax.
func backHolds(op syntax.Op, ctx uint8, eof, nl bool) bool {
	switch op {
	case syntax.OpBeginText:
		return eof
	case syntax.OpEndText:
		return ctx&ctxStart != 0
	case syntax.OpBeginLine:
		return eof || (nl && ctx&ctxStart == 0)
	case syntax.OpEndLine:
		return ctx&(ctxStart|ctxAfter) != 0
	}
	return false
}

// Wyniki osiągalności w good.
const (
	reachYes = 1 + iota
	reachNo
	reachOpen // w toku: pętla przejść bez znaku nie daje osiągalności
)

// reaches mówi, czy z instrukcji pc przejściami bez znaku na pozycji p da się dojść do dopasowania albo do
// instrukcji znaku z jądra kernel (stanu za p). Wyniki zostają w good do następnego nextPosition; visits
// liczy odwiedzone instrukcje.
func (m *Machine) reaches(pc int32, kernel []int32, ctx uint8, eof, nl bool, visits *int) bool {
	d, p := m.dfa, m.p
	stack := append(d.stack[:0], pc)
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		if x < 0 { // koniec instrukcji: wynik z wyników następników
			x = ^x
			stack = stack[:len(stack)-1]
			inst := &p.Insts[x]
			r := uint8(reachNo)
			if d.good[inst.Out] == reachYes || (inst.Op == prog.InstSplit && d.good[inst.Arg] == reachYes) {
				r = reachYes
			}
			d.good[x] = r
			continue
		}
		if m.seen[x] == m.gen {
			stack = stack[:len(stack)-1]
			continue
		}
		m.seen[x] = m.gen
		*visits++
		inst := &p.Insts[x]
		switch inst.Op {
		case prog.InstMatch:
			d.good[x] = reachYes
			stack = stack[:len(stack)-1]
			continue
		case prog.InstChar:
			d.good[x] = reachNo
			if _, ok := slices.BinarySearch(kernel, x); ok {
				d.good[x] = reachYes
			}
			stack = stack[:len(stack)-1]
			continue
		case prog.InstAssert:
			if !backHolds(syntax.Op(inst.Arg), ctx, eof, nl) {
				d.good[x] = reachNo
				stack = stack[:len(stack)-1]
				continue
			}
		}
		d.good[x] = reachOpen
		stack[len(stack)-1] = ^x
		stack = append(stack, inst.Out)
		if inst.Op == prog.InstSplit {
			stack = append(stack, inst.Arg)
		}
	}
	d.stack = stack
	return d.good[pc] == reachYes
}

// buildBack liczy przejście wstecz ze stanu st dla klasy class (znaku przed pozycją stanu albo początku
// napisu) i wpisuje je do tablic. Zwraca false, gdy tablice przekroczyły pamięć.
func (m *Machine) buildBack(st int32, class int) bool {
	d, p := m.dfa, m.p
	ord := int(st) / d.nc
	ctx := d.ctx[ord]
	eof := class == d.nc-1
	nl := class == p.Classes.NL
	kernel := d.arena[d.off[ord]:d.off[ord+1]]
	m.nextPosition()
	visits := 0
	hit := m.reaches(p.Start, kernel, ctx, eof, nl, &visits)
	d.next = d.next[:0]
	if !eof {
		for _, pc := range d.chars {
			inst := &p.Insts[pc]
			visits++
			if p.Classes.Has(inst.CSet, class) && m.reaches(inst.Out, kernel, ctx, eof, nl, &visits) {
				d.next = append(d.next, pc)
			}
		}
	}
	d.peak = max(d.peak, visits)
	at := int(st) + class
	switch {
	case m.maxStates > 0 && visits > m.maxStates:
		d.trans[at] = dfaStates
	case eof:
		d.trans[at] = dfaReject
	default:
		if len(d.trans)+len(d.cost)+len(d.arena) > d.memory {
			return false
		}
		var nctx uint8
		if nl {
			nctx = ctxAfter
		}
		to := d.intern(d.next, nctx) // intern może przenieść tablice, więc wpis po nim
		d.trans[at] = to
	}
	d.cost[at] = int32(visits)
	d.hit[at] = hit
	return true
}

// runBack czyta s wstecz, zaznacza w marks (bit na bajt) każdą pozycję, od której zaczyna się dopasowanie,
// i zapisuje numer stanu każdej pozycji na granicy znaku. Krok jak w runDFA: przejście kosztuje tyle, ile
// instrukcji odwiedza jego wyliczenie.
func (m *Machine) runBack(s string, marks []uint64) *Error {
	d, cl := m.dfa, m.p.Classes
	if 4*(len(d.trans)+len(d.cost)+len(d.arena)) > 3*d.memory {
		d.flush() // przed przebiegiem, nigdy w jego trakcie
	}
	st := d.start[ctxStart]
	if st == dfaUnknown {
		st = d.intern(nil, ctxStart)
		d.start[ctxStart] = st
	}
	if cap(m.ids16) < len(s)+1 {
		m.ids16 = make([]uint16, len(s)+1)
	}
	m.ids16, m.wide = m.ids16[:len(s)+1], false
	limit := m.stepLimit
	if limit <= 0 {
		limit = math.MaxInt64
	}
	steps := m.steps
	nc := d.nc
	pos := len(s)
	for {
		if ord := int(st) / nc; !m.wide && ord > math.MaxUint16 {
			m.widen(pos)
		}
		if m.wide {
			m.ids32[pos] = uint32(int(st) / nc)
		} else {
			m.ids16[pos] = uint16(int(st) / nc)
		}
		class, width := nc-1, 0
		if pos > 0 {
			if c := s[pos-1]; c < utf8.RuneSelf {
				class, width = cl.ASCII(c), 1
			} else {
				var r rune
				r, width = utf8.DecodeLastRuneInString(s[:pos])
				class = cl.Of(r)
			}
		}
		at := int(st) + class
		if d.trans[at] == dfaUnknown && !m.buildBack(st, class) {
			return &Error{CodeBudget, "the tables of the automaton are full"}
		}
		to := d.trans[at]
		steps += int64(d.cost[at])
		if steps > limit {
			m.steps = limit + 1
			return &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
		}
		if d.hit[at] {
			marks[pos>>6] |= 1 << (pos & 63)
		}
		if to < 0 {
			m.steps = steps
			if to == dfaStates {
				return &Error{CodeBudget, fmt.Sprintf("matching needs more than %d states at one position", m.maxStates)}
			}
			return nil
		}
		st = to
		pos -= width
	}
}

// widen przenosi zapisane numery stanów (pozycje od pos do końca) do tablicy 32-bitowej.
func (m *Machine) widen(pos int) {
	n := len(m.ids16)
	if cap(m.ids32) < n {
		m.ids32 = make([]uint32, n)
	}
	m.ids32 = m.ids32[:n]
	for i := pos + 1; i < n; i++ {
		m.ids32[i] = uint32(m.ids16[i])
	}
	m.wide = true
}
