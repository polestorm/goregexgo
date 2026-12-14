package exec

import (
	"fmt"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
	"github.com/polestorm/goregexgo/internal/unitab"
)

// Tor z nawrotami (ADR 0004) wykonuje programy z odwołaniami wstecznymi. Idzie jedną ścieżką naraz, w tej samej
// kolejności pierwszeństwa co tor bez nawrotów, a przy porażce wraca do ostatniego rozgałęzienia. Stos nawrotów
// jest jawny: oprócz rozgałęzień trzyma poprzednie wartości pozycji grup i liczników, które ścieżka zmieniła.
//
// Czas nie jest liniowy, więc pracę ogranicza budżet kroków (Limits.MaxSteps) i limit wpisów stosu; oba dają
// błąd CodeBudget. Program dla tego toru nie ma cykli bez postępu: każda pętla o ciele, które pasuje do napisu
// pustego, jest pętlą z licznikiem i podlega tym samym regułom pustych powtórzeń co w torze bez nawrotów.

// DefaultBacktrackSteps to domyślny budżet kroków jednego wywołania w torze z nawrotami (ADR 0004).
const DefaultBacktrackSteps = 1 << 24

// maxBacktrackStack ogranicza liczbę wpisów stosu nawrotów, czyli pamięć jednego wywołania.
const maxBacktrackStack = 1 << 20

type frameKind uint8

const (
	frameAlt   frameKind = iota // rozgałęzienie: wznów od instrukcji arg na pozycji pos
	frameBody                   // rozgałęzienie pętli z licznikiem: wejdź w ciało pętli arg na pozycji pos
	frameCap                    // przywróć pozycję grupy: caps[arg] = old
	frameCnt                    // przywróć licznik: cnt[arg] = old
	frameBegin                  // przywróć początek powtórzenia: begin[arg] = old
)

type frame struct {
	kind frameKind
	arg  int32
	pos  int
	old  int
}

type backtracker struct {
	stack []frame
	caps  []int
	cnt   []int32
	begin []int
}

func newBacktracker(p *prog.Prog) *backtracker {
	return &backtracker{caps: make([]int, 2*(p.NumGroups+1)), cnt: make([]int32, p.Counters), begin: make([]int, p.Counters)}
}

// backtrack szuka dopasowania od pozycji from (albo dopasowuje cały napis), próbując kolejnych pozycji startu.
func (m *Machine) backtrack(s string, from, groups int, full bool) ([]int, bool, *Error) {
	for start := from; ; {
		ok, err := m.try(s, start, full)
		if err != nil {
			return nil, false, err
		}
		if ok {
			if groups < 0 {
				return nil, true, nil
			}
			return append([]int(nil), m.bt.caps[:2*(groups+1)]...), true, nil
		}
		if full || start >= len(s) {
			return nil, false, nil
		}
		_, width := utf8.DecodeRuneInString(s[start:])
		start += width
	}
}

func (m *Machine) push(kind frameKind, arg int32, pos, old int) *Error {
	b := m.bt
	if len(b.stack) >= maxBacktrackStack {
		return &Error{CodeBudget, fmt.Sprintf("matching needs more than %d entries on the backtracking stack", maxBacktrackStack)}
	}
	b.stack = append(b.stack, frame{kind, arg, pos, old})
	return nil
}

// try dopasowuje program od pozycji start. Po sukcesie pozycje grup są w m.bt.caps.
func (m *Machine) try(s string, start int, full bool) (bool, *Error) {
	p, b := m.p, m.bt
	b.stack = b.stack[:0]
	for i := range b.caps {
		b.caps[i] = -1
	}
	b.caps[0] = start
	pc, pos := p.Start, start
	for {
		m.steps++
		if m.stepLimit > 0 && m.steps > m.stepLimit {
			return false, &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
		}
		inst := &p.Insts[pc]
		ok := true
		var err *Error
		switch inst.Op {
		case prog.InstChar:
			ok = false
			if pos < len(s) {
				c, width := rune(s[pos]), 1
				if c >= utf8.RuneSelf {
					c, width = utf8.DecodeRuneInString(s[pos:])
				}
				if inst.Matches(c) {
					pos, pc, ok = pos+width, inst.Out, true
				}
			}
		case prog.InstMatch:
			if !full || pos == len(s) {
				b.caps[1] = pos
				return true, nil
			}
			ok = false
		case prog.InstJmp:
			pc = inst.Out
		case prog.InstSplit:
			err = m.push(frameAlt, inst.Arg, pos, 0)
			pc = inst.Out
		case prog.InstSave:
			err = m.push(frameCap, inst.Arg, 0, b.caps[inst.Arg])
			b.caps[inst.Arg] = pos
			pc = inst.Out
		case prog.InstAssert:
			if ok = holds(syntax.Op(inst.Arg), s, pos); ok {
				pc = inst.Out
			}
		case prog.InstCntInit:
			err = m.push(frameCnt, int32(inst.Slot), 0, int(b.cnt[inst.Slot]))
			b.cnt[inst.Slot] = 0
			pc = inst.Out
		case prog.InstCntLoop:
			n := b.cnt[inst.Slot]
			iterate := n != exitOnly && (inst.Max < 0 || n < inst.Max)
			leave := n == exitOnly || n >= inst.Min
			switch {
			case iterate && leave && inst.Lazy:
				err = m.push(frameBody, pc, pos, 0)
				pc = inst.Arg
			case iterate:
				if leave {
					err = m.push(frameAlt, inst.Arg, pos, 0)
				}
				if err == nil {
					err = m.push(frameBegin, int32(inst.Slot), 0, b.begin[inst.Slot])
				}
				b.begin[inst.Slot] = pos
				pc = inst.Out
			case leave:
				pc = inst.Arg
			default:
				ok = false
			}
		case prog.InstCntInc:
			// Te same reguły co w torze bez nawrotów (exec.go, InstCntInc).
			n := b.cnt[inst.Slot]
			next := n + 1
			switch {
			case b.begin[inst.Slot] == pos:
				switch {
				case n >= inst.Min:
					ok = false
				case inst.Free:
					next = exitOnly
				}
			case inst.Max < 0 && n >= inst.Min:
				next = n
			}
			if ok {
				err = m.push(frameCnt, int32(inst.Slot), 0, int(n))
				b.cnt[inst.Slot] = next
				pc = inst.Out
			}
		case prog.InstBackref:
			var end int
			if end, ok = m.backref(s, pos, b.caps[2*inst.Arg], b.caps[2*inst.Arg+1], inst.Fold); ok {
				pos, pc = end, inst.Out
			}
		}
		if err != nil {
			return false, err
		}
		if ok {
			continue
		}
		// Porażka: cofnij zmiany do ostatniego rozgałęzienia i idź jego drugą gałęzią.
		for resumed := false; !resumed; {
			if len(b.stack) == 0 {
				return false, nil
			}
			f := b.stack[len(b.stack)-1]
			b.stack = b.stack[:len(b.stack)-1]
			switch f.kind {
			case frameCap:
				b.caps[f.arg] = f.old
			case frameCnt:
				b.cnt[f.arg] = int32(f.old)
			case frameBegin:
				b.begin[f.arg] = f.old
			case frameAlt:
				pc, pos, resumed = f.arg, f.pos, true
			case frameBody:
				loop := &p.Insts[f.arg]
				pos = f.pos
				if err := m.push(frameBegin, int32(loop.Slot), 0, b.begin[loop.Slot]); err != nil {
					return false, err
				}
				b.begin[loop.Slot] = pos
				pc, resumed = loop.Out, true
			}
		}
	}
}

// backref dopasowuje na pozycji pos ciąg znaków s[lo:hi], który ostatnio dopasowała grupa. Grupa, która nie
// brała udziału w dopasowaniu (albo jest jeszcze otwarta), daje napis pusty (F&O 3.1, 5.6.1). Zwraca pozycję za
// dopasowaniem. Porównanie liczy się do budżetu: z flagą i krok na znak; bez niej, gdy pierwszy bajt się zgadza,
// krok na każde zaczęte 16 bajtów (porównanie bajtów jest o tyle tańsze od kroku programu; pomiar w ADR 0004).
func (m *Machine) backref(s string, pos, lo, hi int, fold bool) (int, bool) {
	if lo < 0 || hi < lo {
		return pos, true
	}
	if !fold {
		n := hi - lo
		if n == 0 {
			return pos, true
		}
		if pos+n > len(s) || s[pos] != s[lo] {
			return pos, false
		}
		m.steps += int64(n+15) / 16
		if s[pos:pos+n] != s[lo:hi] {
			return pos, false
		}
		return pos + n, true
	}
	for lo < hi {
		if pos >= len(s) {
			return pos, false
		}
		m.steps++
		a, wa := utf8.DecodeRuneInString(s[lo:hi])
		c, wc := utf8.DecodeRuneInString(s[pos:])
		switch {
		case a == utf8.RuneError && wa == 1:
			// bajt spoza UTF-8 pasuje tylko do takiego samego bajtu
			if s[lo] != s[pos] {
				return pos, false
			}
			wc = 1
		case a != c && !unitab.EqualFold(a, c):
			return pos, false
		}
		lo, pos = lo+wa, pos+wc
	}
	return pos, true
}
