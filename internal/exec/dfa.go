package exec

import (
	"fmt"
	"math"
	"slices"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Ten plik to automat z tablicą przejść dla pytania „czy pasuje” (bez pozycji), dla programów bez liczników.
// Stan automatu to zbiór instrukcji, w których wątki toru bez nawrotów stoją po zużyciu znaku, razem
// z kontekstem kotwic; przejście dla klasy znaków liczymy przy pierwszym użyciu tak samo, jak robi to tor bez
// nawrotów (domknięcie przejść niezużywających znaku, potem krok), i zapamiętujemy. Kolejność pierwszeństwa nie
// jest potrzebna, bo odpowiedź nie zależy od tego, które dopasowanie wygrywa.
//
// Kroki: przejście kosztuje tyle, ile stanów odwiedza jego wyliczenie, także wtedy, gdy wynik jest już
// zapamiętany. Liczba kroków zależy więc tylko od programu i napisu, nie od tego, co maszyna liczyła wcześniej,
// a budżet kroków i limit stanów działają jak w torze bez nawrotów.

const (
	dfaUnknown = -1
	dfaAccept  = -2
	dfaReject  = -3
	dfaStates  = -4 // wyliczenie przejścia przekracza limit stanów na pozycji

	// defaultDFAMemory ogranicza pamięć tablic jednej maszyny (w komórkach po 4 bajty, czyli 1 MB); po
	// przekroczeniu tablice są opróżniane i budowane od nowa.
	defaultDFAMemory = 1 << 18
)

// Numer stanu to początek jego wiersza w tablicach trans i cost (numer kolejny razy liczba klas): pętla
// dopasowania dodaje do niego klasę znaku i nie mnoży. Tablice ctx i off mają indeks kolejny, czyli stan / nc.

// Bity kontekstu stanu.
const (
	ctxStart  = 1 << iota // pozycja 0 napisu
	ctxAfter              // poprzedni znak to #xA
	ctxSearch             // szukanie: na każdej pozycji zaczyna się nowy wątek
)

type dfa struct {
	nc      int      // liczba klas razem z końcem napisu
	trans   []int32  // stan × klasa: następny stan albo wartość ujemna
	cost    []int32  // stan × klasa: kroki przejścia
	off     []int32  // początek jądra stanu w arena; off[i+1] to koniec
	ctx     []uint8  // kontekst stanu
	arena   []int32  // jądra stanów: posortowane numery instrukcji
	index   []int32  // tablica skrótów: numer kolejny stanu plus 1 albo 0; długość to potęga dwójki
	start   [8]int32 // stan początkowy dla kontekstu albo dfaUnknown
	fresh   bool     // tablice właśnie opróżniono: następnego stanu nie wolno odrzucić z braku pamięci
	next    []int32
	stack   []int32
	peak    int
	flushes int
	memory  int  // limit komórek tablic
	first   bool // program ma opis początku dopasowania
	width   int  // długość rekordu jądra: 1 (instrukcja) albo, z licznikami, 2 + liczba liczników
	order   []int32
	sorted  []int32

	// Tryb wstecz (ADR 0010, 0011): patrz back.go.
	back  bool
	hit   []bool  // stan × klasa: na pozycji przed znakiem tej klasy zaczyna się dopasowanie
	good  []uint8 // wynik osiągalności dla instrukcji w bieżącym przejściu
	chars []int32 // instrukcje znaku programu, rosnąco
	abort bool    // tablice przekroczyły pamięć w trakcie przebiegu: numery stanów nie byłyby stałe
}

func newDFA(p *prog.Prog, back bool) *dfa {
	d := &dfa{nc: p.Classes.N + 1, first: p.First != nil && !back, memory: defaultDFAMemory, back: back}
	for i := range d.start {
		d.start[i] = dfaUnknown
	}
	d.width = 1
	if p.Counters > 0 {
		d.width = 2 + p.Counters
	}
	// Miejsce na pierwsze stany jednym przydziałem, najwyżej 32 KB; dalej tablice rosną jak zwykle.
	rows := max(3, min(max(8, len(p.Insts)/2), 4096/d.nc))
	cells := make([]int32, 2*rows*d.nc)
	d.trans, d.cost = cells[:0:rows*d.nc], cells[rows*d.nc:rows*d.nc]
	d.off = append(make([]int32, 0, rows+1), 0)
	d.idle()
	return d
}

func (d *dfa) flush() {
	d.trans, d.cost, d.off, d.ctx, d.arena, d.hit = d.trans[:0], d.cost[:0], d.off[:1], d.ctx[:0], d.arena[:0], d.hit[:0]
	clear(d.index)
	for i := range d.start {
		d.start[i] = dfaUnknown
	}
	d.flushes++
	d.idle()
}

// idle zakłada w pustych tablicach dwa stany szukania bez żywych wątków: numer 0 (po znaku innym niż #xA)
// i nc (po #xA). Z nich wolno przeskoczyć do początku dopasowania, a pętla rozpoznaje je jednym porównaniem.
// Program bez opisu początku dopasowania ich nie ma.
func (d *dfa) idle() {
	if d.first {
		d.intern(nil, ctxSearch)
		d.intern(nil, ctxSearch|ctxAfter)
	}
}

// hash miesza jądro i kontekst stanu (mnożenie przez stałą nieparzystą i przesunięcie na każdą liczbę).
func hash(kernel []int32, ctx uint8) uint32 {
	h := uint64(ctx) + 1
	for _, pc := range kernel {
		h = (h ^ uint64(uint32(pc))) * 0x9e3779b97f4a7c15
		h ^= h >> 29
	}
	return uint32(h ^ h>>32)
}

// slot szuka w tablicy skrótów stanu o jądrze kernel i kontekście ctx: podaje jego miejsce i numer kolejny albo
// wolne miejsce i -1. Wypełnienie jest najwyżej połówkowe, więc wolne miejsce zawsze jest.
func (d *dfa) slot(kernel []int32, ctx uint8) (at, ord int) {
	mask := len(d.index) - 1
	for at = int(hash(kernel, ctx)) & mask; ; at = (at + 1) & mask {
		ord = int(d.index[at]) - 1
		if ord < 0 || d.ctx[ord] == ctx && slices.Equal(d.arena[d.off[ord]:d.off[ord+1]], kernel) {
			return at, ord
		}
	}
}

// intern podaje numer stanu o jądrze kernel i kontekście ctx; tworzy go, gdy go nie ma.
func (d *dfa) intern(kernel []int32, ctx uint8) int32 {
	if 2*(len(d.ctx)+1) > len(d.index) {
		d.index = make([]int32, max(16, 2*len(d.index)))
		for ord, c := range d.ctx {
			at, _ := d.slot(d.arena[d.off[ord]:d.off[ord+1]], c)
			d.index[at] = int32(ord) + 1
		}
	}
	at, ord := d.slot(kernel, ctx)
	if ord >= 0 {
		return int32(ord * d.nc)
	}
	d.index[at] = int32(len(d.ctx)) + 1
	st := int32(len(d.ctx) * d.nc)
	d.ctx = append(d.ctx, ctx)
	d.arena = append(d.arena, kernel...)
	d.off = append(d.off, int32(len(d.arena)))
	for range d.nc {
		d.trans = append(d.trans, dfaUnknown)
		d.cost = append(d.cost, 0)
	}
	if d.back {
		for range d.nc {
			d.hit = append(d.hit, false)
		}
	}
	return st
}

// build liczy przejście ze stanu st dla klasy class i wpisuje je do tablic. Zwraca stan, z którego odczytać
// przejście: st albo, gdy tablice zostały opróżnione, jego nowy numer.
func (m *Machine) build(st int32, class int) int32 {
	d, p := m.dfa, m.p
	ord := int(st) / d.nc
	ctx := d.ctx[ord]
	eof := class == d.nc-1
	nl := class == p.Classes.NL
	m.nextPosition()
	d.stack = d.stack[:0]
	kernel := d.arena[d.off[ord]:d.off[ord+1]]
	d.next = d.next[:0]
	visits, matched := 0, false
	if p.Counters > 0 {
		visits, matched = m.closeCounters(kernel, ctx, class)
	} else {
		if ctx&ctxSearch != 0 {
			d.stack = append(d.stack, p.Start)
		}
		d.stack = append(d.stack, kernel...)
	}
	for len(d.stack) > 0 {
		pc := d.stack[len(d.stack)-1]
		d.stack = d.stack[:len(d.stack)-1]
		if m.seen[pc] == m.gen {
			continue
		}
		m.seen[pc] = m.gen
		visits++
		inst := &p.Insts[pc]
		switch inst.Op {
		case prog.InstChar:
			if !eof && p.Classes.Has(inst.CSet, class) {
				d.next = append(d.next, inst.Out)
			}
		case prog.InstMatch:
			matched = true
		case prog.InstJmp, prog.InstSave:
			d.stack = append(d.stack, inst.Out)
		case prog.InstSplit:
			d.stack = append(d.stack, inst.Arg, inst.Out)
		case prog.InstAssert:
			var ok bool
			switch syntax.Op(inst.Arg) {
			case syntax.OpBeginText:
				ok = ctx&ctxStart != 0
			case syntax.OpEndText:
				ok = eof
			case syntax.OpBeginLine:
				ok = ctx&ctxStart != 0 || (ctx&ctxAfter != 0 && !eof)
			case syntax.OpEndLine:
				ok = eof || nl
			}
			if ok {
				d.stack = append(d.stack, inst.Out)
			}
		}
	}
	d.peak = max(d.peak, visits)
	search := ctx&ctxSearch != 0
	at := int(st) + class
	d.cost[at] = int32(visits)
	switch {
	case m.maxStates > 0 && visits > m.maxStates:
		d.trans[at] = dfaStates
	case matched && (search || eof):
		d.trans[at] = dfaAccept
	case eof || (!search && len(d.next) == 0):
		d.trans[at] = dfaReject
	default:
		d.sortNext()
		nctx := ctx & ctxSearch
		if nl {
			nctx |= ctxAfter
		}
		if (len(d.trans)+len(d.cost)+len(d.arena)) > d.memory && !d.fresh {
			// Opróżnienie: stan st dostaje nowy numer, a przejście liczymy jeszcze raz w pustych tablicach.
			kernel = append([]int32(nil), kernel...)
			d.flush()
			d.fresh = true
			return m.build(d.intern(kernel, ctx), class)
		}
		// intern może przenieść tablice, więc indeks liczymy po nim.
		to := d.intern(d.next, nctx)
		d.fresh = false
		d.trans[at] = to
	}
	return st
}

// sortNext porządkuje jądro następnego stanu i usuwa powtórzenia; jądro to rekordy po d.width liczb.
func (d *dfa) sortNext() {
	if d.width == 1 {
		slices.Sort(d.next)
		d.next = slices.Compact(d.next)
		return
	}
	w := d.width
	d.order = d.order[:0]
	for i := 0; i < len(d.next); i += w {
		d.order = append(d.order, int32(i))
	}
	slices.SortFunc(d.order, func(a, b int32) int { return slices.Compare(d.next[a:int(a)+w], d.next[b:int(b)+w]) })
	d.sorted = d.sorted[:0]
	for i, at := range d.order {
		if i > 0 && slices.Equal(d.next[at:int(at)+w], d.next[d.order[i-1]:int(d.order[i-1])+w]) {
			continue
		}
		d.sorted = append(d.sorted, d.next[at:int(at)+w]...)
	}
	d.next, d.sorted = d.sorted, d.next
}

// closeCounters liczy domknięcie i krok dla programu z licznikami: rekord jądra to instrukcja, poziom pustego
// powtórzenia i liczniki, czyli cały stan wątku toru bez nawrotów, a domknięcie liczy ten sam kod co tam (add).
func (m *Machine) closeCounters(kernel []int32, ctx uint8, class int) (visits int, matched bool) {
	d, p := m.dfa, m.p
	steps, limit, ncap, yesno := m.steps, m.stepLimit, m.ncap, m.yesno
	m.steps, m.stepLimit, m.ncap, m.states, m.yesno = 0, 0, 0, 0, true
	m.inDFA, m.dfaCtx, m.dfaEOF, m.dfaNL = true, ctx, class == d.nc-1, class == p.Classes.NL
	list := m.nlist[:0]
	var err *Error
	for i := 0; i < len(kernel) && err == nil; i += d.width {
		t := thread{pc: kernel[i], empty: uint8(kernel[i+1])}
		copy(t.cnt[:], kernel[i+2:i+d.width])
		err = m.add(&list, &m.ncaps, t, "", 0)
	}
	if ctx&ctxSearch != 0 && err == nil {
		err = m.add(&list, &m.ncaps, thread{pc: p.Start, empty: noEmpty}, "", 0)
	}
	visits = int(m.steps)
	if err != nil {
		visits = m.maxStates + 1 // jedyny możliwy błąd: limit stanów na pozycji
	}
	for i := range list {
		t := &list[i]
		if t.pc < 0 {
			continue // wątek usunięty przez dominujący
		}
		inst := &p.Insts[t.pc]
		if inst.Op == prog.InstMatch {
			matched = true
			continue
		}
		if m.dfaEOF || !p.Classes.Has(inst.CSet, class) {
			continue
		}
		at := len(d.next)
		d.next = append(d.next, inst.Out, noEmpty)
		for range d.width - 2 {
			d.next = append(d.next, 0)
		}
		copy(d.next[at+2:], t.cnt[:p.Insts[inst.Out].Depth])
	}
	m.nlist = list[:0]
	m.steps, m.stepLimit, m.ncap, m.inDFA, m.yesno = steps, limit, ncap, false, yesno
	return visits, matched
}

// runDFA odpowiada, czy napis pasuje (full: cały napis; inaczej: dowolny fragment zaczynający się od from).
func (m *Machine) runDFA(s string, from int, full bool) (bool, *Error) {
	d, cl := m.dfa, m.p.Classes
	var ctx uint8
	if !full {
		ctx |= ctxSearch
	}
	if from == 0 {
		ctx |= ctxStart
	} else if cl.NL >= 0 && s[from-1] == '\n' {
		ctx |= ctxAfter
	}
	st := d.start[ctx]
	if st == dfaUnknown {
		if full {
			d.next = append(d.next[:0], m.p.Start)
			if d.width > 1 {
				d.next = append(d.next, noEmpty)
				for range d.width - 2 {
					d.next = append(d.next, 0)
				}
			}
			st = d.intern(d.next, ctx)
		} else {
			st = d.intern(nil, ctx)
		}
		d.start[ctx] = st
	}
	limit := m.stepLimit
	if limit <= 0 {
		limit = math.MaxInt64
	}
	steps := m.steps
	nc := d.nc
	pos := from
	// Stany szukania bez żywych wątków (numery 0 i nc, patrz idle) i stan początkowy szukania: z nich wolno
	// przeskoczyć do pozycji, na której dopasowanie może się zacząć. Krok za każdy bajt.
	idleMax := int32(-1)
	if d.first && !full {
		idleMax = int32(nc)
		if to := m.p.First.Skip(s, pos); to > pos {
			steps += int64(to - pos)
			pos = to
			st = 0
			if cl.NL >= 0 && s[pos-1] == '\n' {
				st = int32(nc)
			}
		}
	}
	for {
		if st <= idleMax {
			if to := m.p.First.Skip(s, pos); to > pos {
				steps += int64(to - pos)
				pos = to
				st = 0
				if cl.NL >= 0 && s[pos-1] == '\n' {
					st = int32(nc)
				}
			}
		}
		class, width := nc-1, 0
		if pos < len(s) {
			if c := s[pos]; c < utf8.RuneSelf {
				class, width = cl.ASCII(c), 1
			} else {
				var r rune
				r, width = utf8.DecodeRuneInString(s[pos:])
				class = cl.Of(r)
			}
		}
		at := int(st) + class
		to := d.trans[at]
		if to == dfaUnknown {
			st = m.build(st, class)
			at = int(st) + class
			to = d.trans[at]
		}
		steps += int64(d.cost[at])
		if steps > limit {
			m.steps = limit + 1 // jak w torze bez nawrotów: praca staje na pierwszym kroku ponad budżet
			return false, &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
		}
		if to < 0 {
			m.steps = steps
			switch to {
			case dfaAccept:
				return true, nil
			case dfaStates:
				return false, &Error{CodeBudget, fmt.Sprintf("matching needs more than %d states at one position", m.maxStates)}
			}
			return false, nil
		}
		st = to
		pos += width
	}
}
