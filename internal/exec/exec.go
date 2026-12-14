// Package exec wykonuje program (internal/prog) na napisie. Ten plik to tor bez nawrotów: wszystkie wątki
// automatu idą przez napis jednocześnie, znak po znaku, w kolejności pierwszeństwa. Stan wątku to numer
// instrukcji i wartości liczników, które w tej instrukcji są czynne; dwa wątki w tym samym stanie na tej samej
// pozycji mają tę samą przyszłość, więc zostaje ten o wyższym pierwszeństwie. Stąd gwarancja: na każdej pozycji
// napisu jest najwyżej tyle wątków, ile stanów (nie więcej niż prog.Prog.Cost), i nigdy więcej niż
// Limits.MaxStates.
//
// Semantyka: wygrywa dopasowanie zaczynające się najwcześniej, a wśród nich to o najwyższym pierwszeństwie
// (pierwsza alternatywa, licznik zachłanny woli kolejne powtórzenie, leniwy wyjście). Ścieżka nie odwiedza
// tego samego stanu dwa razy na tej samej pozycji. Pętla, której ciało pasuje do napisu pustego, jest zawsze
// pętlą z licznikiem: powtórzenie nieobowiązkowe (ponad Min), które nie zużyło znaku, jest odrzucane.
// Powtórzenie obowiązkowe może być puste. Jeśli ciało pętli pasuje do napisu pustego na każdej pozycji, pozostałe
// obowiązkowe też uznaje się wtedy za puste i wątek może już tylko wyjść z pętli: zbiór dopasowywanych napisów
// jest ten sam, a pętla nie liczy pustych powtórzeń po jednym. Jeśli ciało jest puste tylko dzięki kotwicy,
// powtórzenia liczymy po jednym.
package exec

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Code to stały kod błędu dopasowania.
type Code string

// CodeBudget: dopasowanie przekroczyło limit wątków albo budżet kroków.
const CodeBudget Code = "budget"

// Error to błąd dopasowania ze stałym kodem.
type Error struct {
	Code    Code
	Message string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// Domyślny budżet kroków jednego wywołania w torze bez nawrotów (ADR 0003, zmiana z 2026-12-14): stała część
// i dodatek na każdy bajt napisu, żeby zwykłe wyrażenie na długim napisie nigdy go nie wyczerpało, a wyrażenie
// z tysiącami stanów na pozycję kończyło się po około dwóch sekundach zamiast po kilkunastu.
const (
	DefaultSteps        = 1 << 26
	DefaultStepsPerByte = 32
)

// DefaultMaxStates to domyślny limit stanów na jednej pozycji napisu (docs/adr/0003-limits.md: najgorszy
// przypadek pracuje do błędu około 1,3 s).
const DefaultMaxStates = 1 << 14

// Limits ogranicza pracę dopasowania. Zero oznacza wartość domyślną, wartość ujemna brak limitu.
type Limits struct {
	// MaxStates ogranicza liczbę stanów (instrukcja i wartości liczników) odwiedzanych na jednej pozycji
	// napisu. Program, którego Cost mieści się w limicie, nigdy go nie przekroczy.
	MaxStates int
	// MaxSteps ogranicza łączną liczbę kroków jednego wywołania (Search, Full albo całego FindAll). Wartość
	// domyślna w torze bez nawrotów to DefaultSteps plus DefaultStepsPerByte na bajt napisu, w torze
	// z nawrotami DefaultBacktrackSteps.
	MaxSteps int64
}

// exitOnly jako wartość licznika oznacza wątek, który po pustym powtórzeniu może już tylko wyjść z pętli.
const exitOnly = -1

type thread struct {
	pc  int32
	cnt [prog.MaxCounterDepth]int32 // liczniki pętli
	// empty to numer najbardziej zewnętrznej pętli z licznikiem, której bieżące powtórzenie niczego jeszcze nie
	// zużyło (wtedy to samo dotyczy pętli w niej zagnieżdżonych), albo noEmpty. Należy do stanu: od niego
	// zależy, czy powtórzenie okaże się puste.
	empty uint8
	cap   int32 // początek pozycji grup wątku w tablicy pozycji jego listy
}

const noEmpty = 255

type stateKey struct {
	pc    int32
	cnt   [prog.MaxCounterDepth]int32
	empty uint8
}

// Machine wykonuje jeden program. Nie jest bezpieczna dla równoczesnych wywołań: każda gorutyna ma własną.
type Machine struct {
	p         *prog.Prog
	maxStates int
	maxSteps  int64 // ustawienie: zero to wartość domyślna toru, wartość ujemna to brak budżetu
	stepLimit int64 // budżet bieżącego wywołania; zero to brak
	steps     int64

	clist, nlist []thread
	ccaps, ncaps []int // pozycje grup wątków obu list, po ncap na wątek; zapis pozycji dopisuje kopię
	stack        []thread
	sclist       []slim // listy i stos toru dla programu bez liczników (slim.go)
	snlist       []slim
	sstack       []slim
	matched      []int    // pozycje ostatniego dopasowania; run zwraca wycinek tej tablicy
	flat         []int    // FindAll: pozycje kolejnych dopasowań
	seen         []uint32 // stany bez liczników: numer pozycji, na której instrukcję odwiedzono
	gen          uint32
	seenCnt      map[stateKey]struct{} // stany z licznikami, dla bieżącej pozycji
	states       int                   // stany odwiedzone na bieżącej pozycji
	peak         int                   // największa liczba stanów na jednej pozycji w ostatnim wywołaniu
	ncap         int

	bt        *backtracker // tor z nawrotami, gdy program go wymaga
	dfa       *dfa         // automat z tablicą przejść dla pytania bez pozycji, gdy program ma klasy znaków
	keepSteps bool         // FindAll: kroki kolejnych szukań sumują się do jednego budżetu

	// Domknięcie liczone dla automatu (dfa.go): kotwice sprawdza kontekst stanu, nie napis.
	inDFA         bool
	dfaCtx        uint8
	dfaEOF, dfaNL bool
}

// New tworzy maszynę dla programu.
func New(p *prog.Prog, lim Limits) *Machine {
	m := &Machine{p: p, seen: make([]uint32, len(p.Insts)), maxStates: lim.MaxStates, maxSteps: lim.MaxSteps}
	if m.maxStates == 0 {
		m.maxStates = DefaultMaxStates
	}
	if p.Backtrack {
		m.bt = newBacktracker(p)
		return m
	}
	if p.Counters > 0 {
		m.seenCnt = map[stateKey]struct{}{}
	}
	if p.Classes != nil {
		m.dfa = newDFA(p)
	}
	return m
}

// SetMaxSteps ustawia budżet kroków następnych wywołań, tak jak Limits.MaxSteps: zero to wartość domyślna toru,
// wartość ujemna to brak budżetu.
func (m *Machine) SetMaxSteps(n int64) { m.maxSteps = n }

// budget ustala budżet kroków wywołania na napisie s.
func (m *Machine) budget(s string) {
	switch {
	case m.maxSteps > 0:
		m.stepLimit = m.maxSteps
	case m.maxSteps < 0:
		m.stepLimit = 0
	case m.bt != nil:
		m.stepLimit = DefaultBacktrackSteps
	default:
		m.stepLimit = DefaultSteps + DefaultStepsPerByte*int64(len(s))
	}
}

// Steps podaje liczbę kroków (odwiedzin stanu) ostatniego wywołania Search albo Full, a Peak największą liczbę
// stanów odwiedzonych na jednej pozycji napisu. Obie liczby zależą tylko od programu i napisu, więc testy
// gwarancji czasu i pamięci nie mierzą zegara.
func (m *Machine) Steps() int64 { return m.steps }

// Peak: patrz Steps.
func (m *Machine) Peak() int {
	if m.dfa != nil {
		return max(m.peak, m.states, m.dfa.peak)
	}
	return max(m.peak, m.states)
}

// Search szuka pierwszego dopasowania zaczynającego się na pozycji from albo dalej. Kotwice widzą cały napis s.
// groups to liczba grup, których pozycje wywołujący chce poznać: -1 żadnych (wynik to tylko odpowiedź, czy
// jest dopasowanie), 0 tylko całość, n całość i grupy od 1 do n. Wynik to pary indeksów bajtów, -1 dla grupy,
// która nie brała udziału.
func (m *Machine) Search(s string, from, groups int) ([]int, bool, *Error) {
	caps, ok, err := m.run(s, from, groups, false)
	return slices.Clone(caps), ok, err
}

// Full dopasowuje cały napis s.
func (m *Machine) Full(s string, groups int) ([]int, bool, *Error) {
	caps, ok, err := m.run(s, 0, groups, true)
	return slices.Clone(caps), ok, err
}

func (m *Machine) nextPosition() {
	m.gen++
	if m.gen == 0 { // przepełnienie numeru pozycji: zacznij od nowa
		clear(m.seen)
		m.gen = 1
	}
	if len(m.seenCnt) > 0 {
		clear(m.seenCnt)
	}
	m.peak = max(m.peak, m.states)
	m.states = 0
}

// run wykonuje Search albo Full. Zwrócone pozycje leżą w pamięci maszyny i są ważne do następnego wywołania.
func (m *Machine) run(s string, from, groups int, full bool) ([]int, bool, *Error) {
	p := m.p
	// Każdy znak zajmuje co najmniej jeden bajt, więc napis krótszy w bajtach niż najkrótsze dopasowanie
	// w znakach nie pasuje. To rozstrzyga a{2147483647} na krótkim napisie bez żadnej pracy.
	if !m.keepSteps {
		m.steps = 0
	}
	m.budget(s)
	if from < 0 || from > len(s) || p.MinLen > int64(len(s)-from) {
		return nil, false, nil
	}
	groups = min(groups, p.NumGroups)
	if m.bt != nil {
		return m.backtrack(s, from, groups, full)
	}
	if groups < 0 && m.dfa != nil {
		ok, err := m.runDFA(s, from, full)
		return nil, ok, err
	}
	m.ncap = 2 * (groups + 1)
	if p.Counters == 0 && groups >= 0 {
		return m.runSlim(s, from, full)
	}
	m.states, m.peak = 0, 0
	m.clist, m.nlist = m.clist[:0], m.nlist[:0]
	m.ccaps = m.ccaps[:0]
	matched := m.matched[:0]
	found := false
	pos := from
	m.nextPosition()
	for {
		if !found && !full && len(m.clist) == 0 && p.First != nil {
			// Żaden wątek nie żyje: do pozycji, na której dopasowanie może się zacząć. Krok za każdy bajt.
			if to := p.First.Skip(s, pos); to > pos {
				m.steps += int64(to - pos)
				pos = to
				m.nextPosition() // inna pozycja: stany odwiedzone na poprzedniej się nie liczą
			}
		}
		if !found && (!full || pos == from) {
			at := len(m.ccaps)
			for range m.ncap {
				m.ccaps = append(m.ccaps, -1)
			}
			if m.ncap > 0 {
				m.ccaps[at] = pos
			}
			if err := m.add(&m.clist, &m.ccaps, thread{pc: p.Start, cap: int32(at), empty: noEmpty}, s, pos); err != nil {
				return nil, false, err
			}
		}
		if len(m.clist) == 0 && (found || full) {
			break
		}
		c, width := rune(-1), 0
		if pos < len(s) {
			c, width = rune(s[pos]), 1
			if c >= utf8.RuneSelf {
				c, width = utf8.DecodeRuneInString(s[pos:])
			}
		}
		m.nextPosition()
		m.nlist, m.ncaps = m.nlist[:0], m.ncaps[:0]
		for i := range m.clist {
			t := &m.clist[i]
			inst := &p.Insts[t.pc]
			if inst.Op == prog.InstMatch {
				if full && pos != len(s) {
					continue
				}
				found = true
				if m.ncap > 0 {
					matched = append(matched[:0], m.ccaps[int(t.cap):int(t.cap)+m.ncap]...)
					matched[1] = pos
				}
				break // wątki o niższym pierwszeństwie przegrywają z tym dopasowaniem
			}
			if c >= 0 && inst.Matches(c) {
				next := *t
				next.pc, next.empty, next.cap = inst.Out, noEmpty, int32(len(m.ncaps))
				m.ncaps = append(m.ncaps, m.ccaps[int(t.cap):int(t.cap)+m.ncap]...)
				if err := m.add(&m.nlist, &m.ncaps, next, s, pos+width); err != nil {
					return nil, false, err
				}
			}
		}
		m.clist, m.nlist = m.nlist, m.clist
		m.ccaps, m.ncaps = m.ncaps, m.ccaps
		if pos == len(s) {
			break
		}
		pos += width
	}
	m.matched = matched
	if !found {
		return nil, false, nil
	}
	return matched, true, nil
}

// add dopisuje do listy wszystkie wątki czekające na znak albo na dopasowanie, do których z t prowadzą przejścia
// niezużywające znaku, w kolejności pierwszeństwa. Stos zamiast rekurencji: głębokość nie zależy od programu.
func (m *Machine) add(list *[]thread, caps *[]int, t thread, s string, pos int) *Error {
	p := m.p
	m.stack = append(m.stack[:0], t)
	for len(m.stack) > 0 {
		t := m.stack[len(m.stack)-1]
		m.stack = m.stack[:len(m.stack)-1]
		inst := &p.Insts[t.pc]
		if inst.Depth == 0 {
			if m.seen[t.pc] == m.gen {
				continue
			}
			m.seen[t.pc] = m.gen
		} else {
			key := stateKey{pc: t.pc, empty: t.empty}
			copy(key.cnt[:inst.Depth], t.cnt[:inst.Depth])
			if _, dup := m.seenCnt[key]; dup {
				continue
			}
			m.seenCnt[key] = struct{}{}
		}
		m.steps++
		m.states++
		if m.maxStates > 0 && m.states > m.maxStates {
			return &Error{CodeBudget, fmt.Sprintf("matching needs more than %d states at one position", m.maxStates)}
		}
		if m.stepLimit > 0 && m.steps > m.stepLimit {
			return &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
		}
		switch inst.Op {
		case prog.InstChar, prog.InstMatch:
			*list = append(*list, t)
		case prog.InstJmp:
			t.pc = inst.Out
			m.stack = append(m.stack, t)
		case prog.InstSplit:
			alt := t
			alt.pc = inst.Arg
			t.pc = inst.Out
			m.stack = append(m.stack, alt, t)
		case prog.InstSave:
			if int(inst.Arg) < m.ncap {
				at := len(*caps)
				*caps = append(*caps, (*caps)[int(t.cap):int(t.cap)+m.ncap]...)
				(*caps)[at+int(inst.Arg)] = pos
				t.cap = int32(at)
			}
			t.pc = inst.Out
			m.stack = append(m.stack, t)
		case prog.InstAssert:
			if m.holds(syntax.Op(inst.Arg), s, pos) {
				t.pc = inst.Out
				m.stack = append(m.stack, t)
			}
		case prog.InstCntInit:
			t.cnt[inst.Slot] = 0
			t.pc = inst.Out
			m.stack = append(m.stack, t)
		case prog.InstCntLoop:
			n := t.cnt[inst.Slot]
			iterate := n != exitOnly && (inst.Max < 0 || n < inst.Max)
			leave := n == exitOnly || n >= inst.Min
			body, exit := t, t
			body.pc, body.empty = inst.Out, min(t.empty, inst.Slot)
			exit.pc = inst.Arg
			// Na stos najpierw to, co ma niższe pierwszeństwo.
			if inst.Lazy {
				if iterate {
					m.stack = append(m.stack, body)
				}
				if leave {
					m.stack = append(m.stack, exit)
				}
			} else {
				if leave {
					m.stack = append(m.stack, exit)
				}
				if iterate {
					m.stack = append(m.stack, body)
				}
			}
		case prog.InstCntInc:
			switch n := t.cnt[inst.Slot]; {
			case t.empty <= inst.Slot:
				switch {
				case n >= inst.Min:
					continue // puste powtórzenie nieobowiązkowe: zamiast niego było wyjście z pętli
				case inst.Free:
					// Puste powtórzenie obowiązkowe, a ciało pasuje do napisu pustego wszędzie: pozostałe
					// obowiązkowe też mogą być puste, w dowolnym miejscu, więc wątek może już tylko wyjść.
					t.cnt[inst.Slot] = exitOnly
				default:
					// Ciało jest puste tylko dzięki kotwicy, czyli tylko na niektórych pozycjach: liczymy
					// powtórzenia po jednym.
					t.cnt[inst.Slot] = n + 1
				}
			case inst.Max < 0 && n >= inst.Min:
				// bez górnej granicy liczy się tylko to, czy osiągnięto Min
			default:
				t.cnt[inst.Slot] = n + 1
			}
			if t.empty >= inst.Slot {
				t.empty = noEmpty // powtórzenie się skończyło; pętle zewnętrzne coś już zużyły
			}
			t.pc = inst.Out
			m.stack = append(m.stack, t)
		}
	}
	return nil
}

// holds sprawdza kotwicę na pozycji pos napisu s albo, w domknięciu dla automatu, w kontekście stanu.
func (m *Machine) holds(op syntax.Op, s string, pos int) bool {
	if m.inDFA {
		switch op {
		case syntax.OpBeginText:
			return m.dfaCtx&ctxStart != 0
		case syntax.OpEndText:
			return m.dfaEOF
		case syntax.OpBeginLine:
			return m.dfaCtx&ctxStart != 0 || (m.dfaCtx&ctxAfter != 0 && !m.dfaEOF)
		case syntax.OpEndLine:
			return m.dfaEOF || m.dfaNL
		}
		return false
	}
	return holds(op, s, pos)
}

func holds(op syntax.Op, s string, pos int) bool {
	switch op {
	case syntax.OpBeginText:
		return pos == 0
	case syntax.OpEndText:
		return pos == len(s)
	case syntax.OpBeginLine:
		return pos == 0 || (s[pos-1] == '\n' && pos < len(s))
	case syntax.OpEndLine:
		return pos == len(s) || s[pos] == '\n'
	}
	return false
}

// FindAll podaje kolejne nienakładające się dopasowania, każde jako pary indeksów jak w Search. Dopasowanie
// puste, które styka się z końcem poprzedniego dopasowania, jest pomijane (tak samo liczy pakiet regexp z Go).
func (m *Machine) FindAll(s string, groups int) ([][]int, *Error) {
	// Pozycje kolejnych dopasowań zbieramy w pamięci maszyny, a wynik alokujemy raz, w dokładnym rozmiarze.
	flat := m.flat[:0]
	defer func() { m.flat = flat[:0] }()
	groups = min(max(groups, 0), m.p.NumGroups)
	width := 2 * (groups + 1)
	m.steps, m.keepSteps = 0, true
	defer func() { m.keepSteps = false }()
	pos, prevEnd := 0, -1
	for pos <= len(s) {
		caps, ok, err := m.run(s, pos, groups, false)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		start, end := caps[0], caps[1]
		if end > start || start != prevEnd {
			flat = append(flat, caps...)
		}
		prevEnd = end
		switch {
		case end > pos:
			pos = end
		case pos < len(s):
			_, width := utf8.DecodeRuneInString(s[pos:])
			pos += width
		default:
			pos++
		}
	}
	if len(flat) == 0 {
		return nil, nil
	}
	out := slices.Clone(flat)
	all := make([][]int, len(out)/width)
	for i := range all {
		all[i] = out[i*width : (i+1)*width : (i+1)*width]
	}
	return all, nil
}
