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
	"strings"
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

// requiredFullLen: od tej długości napisu dopasowanie całego napisu sprawdza najpierw znaki wymagane.
const requiredFullLen = 64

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

// Dominacja stanów z licznikami. Dla pętli x{n,m} o skończonym m dwa wątki w tej samej instrukcji, które różnią
// się tylko wartością licznika, obie co najmniej n, nie są równorzędne: ten z mniejszą wartością może wszystko
// to, co drugi (wyjść może każdy, a powtórzeń zostało mu więcej). Wątek zdominowany przez wątek o wyższym
// pierwszeństwie nie może więc dać zwycięskiego dopasowania i jest odrzucany, tak jak wątek w tym samym stanie.
// Gdy pytanie brzmi tylko „czy pasuje”, pierwszeństwo nie ma znaczenia i wątek dominujący usuwa zdominowane
// także wtedy, gdy przyszedł po nich. Dzięki temu .{0,65535} szukane w długim napisie ma na pozycji jeden wątek,
// a nie tyle, ile jest możliwych początków.
//
// freeMark w kluczu stanu zastępuje wartość licznika, która podlega dominacji; cntInfo mówi, które liczniki
// instrukcji mają skończoną górną granicę i od jakiej wartości wolno z pętli wyjść.
const freeMark = -2

type cntInfo struct {
	bounded uint8 // bit s: pętla licznika s ma skończone Max
	min     [prog.MaxCounterDepth]int32
}

// domCap to największa liczba wzajemnie nieporównywalnych wektorów liczników pamiętanych dla jednego klucza;
// kolejne są pamiętane dokładnie (bez dominacji). Przy jednym liczniku podlegającym dominacji wystarcza jeden.
const domCap = 4

type domEntry struct {
	n   int
	vec [domCap][prog.MaxCounterDepth]int32
	at  [domCap]int32 // numer wątku na liście albo -1, gdy stan nie czeka na znak
}

// counterInfo wylicza cntInfo każdej instrukcji. Kompilator wydaje pętlę z licznikiem jako ciąg CntInit,
// CntLoop, ciało, CntInc, więc pętle otaczające instrukcję daje stos prowadzony wzdłuż programu.
func counterInfo(p *prog.Prog) []cntInfo {
	info := make([]cntInfo, len(p.Insts))
	var stack []int32
	for pc := range p.Insts {
		in := &p.Insts[pc]
		if in.Op == prog.InstCntLoop {
			stack = append(stack, int32(pc))
		}
		ci := &info[pc]
		for slot, loop := range stack[:min(len(stack), int(in.Depth))] {
			l := &p.Insts[loop]
			if l.Max >= 0 {
				ci.bounded |= 1 << slot
			}
			ci.min[slot] = l.Min
		}
		if in.Op == prog.InstCntInc {
			stack = stack[:len(stack)-1]
		}
	}
	return info
}

// Zbiór liczników. Pętla x{n,m}, której ciało to jeden znak i która nie leży w innej pętli z licznikiem, ma
// w pytaniu „czy pasuje” jeden wątek na wszystkie wartości licznika: kolejkę numerów znaków, na których do pętli
// wchodzono. Wartość licznika wejścia to liczba znaków od tego wejścia, więc zużycie znaku zwiększa wszystkie
// naraz bez żadnej pracy; z pętli wolno wyjść, gdy najstarsze wejście ma co najmniej n, a wejście, które
// osiągnęło m, wypada z przodu kolejki. Z wejść o wartości co najmniej n zostaje najmłodsze (dominacja wyżej).
// Krok kosztuje więc stałą pracę zamiast pracy na każdą wartość licznika: x{3000} szukane w długim ciągu x.
// Pozycji grup tak policzyć się nie da (każde wejście miałoby własne), stąd tylko pytanie bez pozycji.
type counterSet struct {
	loop    int32 // instrukcja CntLoop
	entries []int // numery znaków wejść, rosnąco
	gen     uint32
}

// counterSets szuka pętli, które mogą mieć zbiór liczników; sets[pc] to numer zbioru dla instrukcji znaku
// będącej całym ciałem takiej pętli albo -1.
func counterSets(p *prog.Prog) (at []int32, sets []counterSet) {
	for pc := range p.Insts {
		loop := &p.Insts[pc]
		if loop.Op != prog.InstCntLoop || loop.Depth != 1 {
			continue
		}
		body := &p.Insts[loop.Out]
		if body.Op != prog.InstChar {
			continue
		}
		if inc := &p.Insts[body.Out]; inc.Op != prog.InstCntInc || inc.Out != int32(pc) {
			continue
		}
		if at == nil {
			at = make([]int32, len(p.Insts))
			for i := range at {
				at[i] = -1
			}
		}
		at[loop.Out] = int32(len(sets))
		sets = append(sets, counterSet{loop: int32(pc)})
	}
	return at, sets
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
	seenCnt      stateTab  // stany z licznikami, dla bieżącej pozycji
	cinfo        []cntInfo // liczniki instrukcji podlegające dominacji
	dom          stateTab  // klucz stanu z freeMark: numer wpisu w doms, dla bieżącej pozycji
	doms         []domEntry
	domEnt       int32 // wpis i miejsce w nim dla stanu właśnie odwiedzonego albo -1
	domSlot      int
	yesno        bool    // pytanie bez pozycji: pierwszeństwo wątków nie ma znaczenia
	setAt        []int32 // zbiory liczników (tylko gdy program nie ma automatu z tablicą przejść)
	sets         []counterSet
	useSets      bool // bieżące wywołanie używa zbiorów liczników
	addIdx       int  // numer znaku, na którym add dopisuje wątki
	states       int  // stany odwiedzone na bieżącej pozycji
	peak         int  // największa liczba stanów na jednej pozycji w ostatnim wywołaniu
	ncap         int

	bt        *backtracker // tor z nawrotami, gdy program go wymaga
	dfa       *dfa         // automat z tablicą przejść dla pytania bez pozycji, gdy program ma klasy znaków
	noSingle  bool         // testy zgodności: nie używaj tablicy programu jednoznacznego
	noBack    bool         // testy zgodności: FindAll bez mapy początków (ADR 0010)
	back      *Machine     // FindAll: maszyna przebiegu wstecz (back.go)
	marks     []uint64     // FindAll: mapa początków dopasowań, bit na bajt
	anchor    bool         // szukanie tylko od pozycji from: bez przeskoku i bez dokładania startów
	live      *Machine     // szukanie z odcinaniem: maszyna przebiegu wstecz z zapisanymi stanami pozycji
	ids16     []uint16     // maszyna przebiegu wstecz: numer stanu dla każdej pozycji
	ids32     []uint32     // to samo, gdy automat ma 65 536 stanów albo więcej
	wide      bool         // bieżący przebieg zapisał numery w ids32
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
		m.cinfo = counterInfo(p)
		if p.Classes == nil {
			m.setAt, m.sets = counterSets(p)
		}
	}
	if p.Classes != nil {
		m.dfa = newDFA(p, false)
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
		for i := range m.sets {
			m.sets[i].gen = 0
		}
	}
	m.seenCnt.reset()
	if m.dom.n > 0 {
		m.dom.reset()
		m.doms = m.doms[:0]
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
	if !m.anchor && (!full || len(s)-from >= requiredFullLen) {
		// Znak, bez którego dopasowania nie ma: gdy brakuje go w reszcie napisu, odpowiedź jest gotowa. Krok
		// za każdy bajt, jak przy przeskoku do początku dopasowania. Przy dopasowaniu całego napisu tylko dla
		// napisów od requiredFullLen bajtów: krótką wartość szybciej jest po prostu przeczytać.
		for _, r := range p.Required {
			if strings.Index(s[from:], r) >= 0 {
				continue
			}
			m.steps += int64(len(s) - from)
			if m.stepLimit > 0 && m.steps > m.stepLimit {
				m.steps = m.stepLimit + 1
				return nil, false, &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
			}
			return nil, false, nil
		}
	}
	groups = min(groups, p.NumGroups)
	if m.bt != nil {
		return m.backtrack(s, from, groups, full)
	}
	if groups < 0 && m.dfa != nil {
		ok, err := m.runDFA(s, from, full)
		return nil, ok, err
	}
	if groups >= 0 && p.Counters > 0 {
		// Program z licznikami: tor z pozycjami nie może usuwać wątków tak jak pytanie bez pozycji i na
		// napisie bez dopasowania potrafi dojść do limitu stanów. Najpierw więc samo pytanie, czy dopasowanie
		// jest; jego kroki liczą się do tego samego budżetu.
		keep := m.keepSteps
		m.keepSteps = true
		_, ok, err := m.run(s, from, -1, full)
		m.keepSteps = keep
		if err != nil || !ok {
			return nil, false, err
		}
	}
	m.ncap = 2 * (groups + 1)
	m.yesno = groups < 0
	if p.Counters == 0 && groups >= 0 {
		if t := m.singleTable(full); t != nil {
			m.states, m.peak = 1, 1
			caps, ok, rest, err := m.runSingle(t, s, from)
			if rest < 0 {
				return caps, ok, err
			}
			from = rest
		}
		return m.runSlim(s, from, full)
	}
	m.states, m.peak = 0, 0
	m.useSets = m.yesno && m.sets != nil
	for i := range m.sets {
		m.sets[i].entries = m.sets[i].entries[:0]
	}
	idx := 0 // numer znaku; rośnie z pozycją, a przy przeskoku o liczbę bajtów (żaden wątek wtedy nie żyje)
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
				idx += to - pos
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
			m.addIdx = idx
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
		m.addIdx = idx + 1
		for i := range m.clist {
			t := &m.clist[i]
			if t.pc < 0 {
				continue // wątek usunięty przez dominujący
			}
			inst := &p.Insts[t.pc]
			if m.useSets && m.setAt[t.pc] >= 0 {
				if err := m.stepSet(t.pc, c, idx, s, pos+width); err != nil {
					return nil, false, err
				}
				continue
			}
			if inst.Op == prog.InstMatch {
				if full && pos != len(s) {
					continue
				}
				found = true
				if m.yesno {
					// Pytanie bez pozycji: pierwsze dopasowanie wystarcza, dłuższego nie szukamy.
					m.matched = matched
					return matched, true, nil
				}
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
		idx++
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
		} else if m.visited(*list, &t, int(inst.Depth)) {
			continue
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
			if m.useSets && m.setAt[t.pc] >= 0 {
				// Wejście do pętli ze zbiorem liczników: licznik jest tu zawsze zerem, bo powtórzenia liczy zbiór.
				set := &m.sets[m.setAt[t.pc]]
				if n := len(set.entries); n == 0 || set.entries[n-1] != m.addIdx {
					set.entries = append(set.entries, m.addIdx)
				}
				if set.gen != m.gen {
					set.gen = m.gen
					*list = append(*list, thread{pc: t.pc, empty: noEmpty})
				}
				continue
			}
			if inst.Depth > 0 && m.domEnt >= 0 {
				m.doms[m.domEnt].at[m.domSlot] = int32(len(*list))
			}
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

// stepSet zużywa znak c (albo koniec napisu, c ujemne) wątkiem zbioru liczników w instrukcji pc: idx to numer
// zużywanego znaku, next pozycja po nim.
func (m *Machine) stepSet(pc int32, c rune, idx int, s string, next int) *Error {
	m.steps++
	m.states++
	if m.stepLimit > 0 && m.steps > m.stepLimit {
		return &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
	}
	set := &m.sets[m.setAt[pc]]
	loop := &m.p.Insts[set.loop]
	q := set.entries
	live := len(q) // wejścia sprzed tego znaku; ostatnie może być wejściem już dopisanym dla następnej pozycji
	if live > 0 && q[live-1] == idx+1 {
		live--
	}
	if c < 0 || !m.p.Insts[pc].Matches(c) {
		set.entries = q[live:]
		if len(set.entries) > 0 && set.gen != m.gen {
			set.gen = m.gen
			m.nlist = append(m.nlist, thread{pc: pc, empty: noEmpty})
		}
		return nil
	}
	head := 0
	for live-head >= 2 && idx+1-q[head+1] >= int(loop.Min) {
		head++ // młodsze wejście też może już wyjść, a powtórzeń zostało mu więcej
	}
	leave := false
	if live > head {
		v := idx + 1 - q[head]
		leave = v >= int(loop.Min)
		if loop.Max >= 0 && v >= int(loop.Max) {
			head++
		}
	}
	set.entries = q[head:]
	if leave {
		// add może dopisać do tego zbioru nowe wejście, dlatego kolejka jest już zapisana.
		if err := m.add(&m.nlist, &m.ncaps, thread{pc: loop.Arg, empty: noEmpty}, s, next); err != nil {
			return err
		}
	}
	if len(set.entries) > 0 && set.gen != m.gen {
		set.gen = m.gen
		m.nlist = append(m.nlist, thread{pc: pc, empty: noEmpty})
	}
	return nil
}

// visited mówi, czy stan wątku t z licznikami (depth czynnych) był już na tej pozycji odwiedzony albo jest
// zdominowany przez odwiedzony; jeśli nie, zapisuje go. W pytaniu bez pozycji usuwa z listy wątki, które t
// dominuje.
func (m *Machine) visited(list []thread, t *thread, depth int) bool {
	m.domEnt = -1
	key := stateKey{pc: t.pc, empty: t.empty}
	copy(key.cnt[:depth], t.cnt[:depth])
	ci := &m.cinfo[t.pc]
	exact := key
	var free uint8
	for s := 0; s < depth; s++ {
		if ci.bounded&(1<<s) != 0 && t.cnt[s] >= ci.min[s] {
			free |= 1 << s
			key.cnt[s] = freeMark
		}
	}
	if free != 0 {
		slot, ok := m.dom.insert(&key, depth)
		if !ok {
			m.dom.vals[slot] = int32(len(m.doms))
			m.doms = append(m.doms, domEntry{})
		}
		ei := m.dom.vals[slot]
		e := &m.doms[ei]
		w := 0
		for i := 0; i < e.n; i++ {
			le, ge := true, true // wpis ≤ t; t ≤ wpis
			for s := 0; s < depth; s++ {
				if free&(1<<s) == 0 {
					continue
				}
				a, b := e.vec[i][s], t.cnt[s]
				le, ge = le && a <= b, ge && a >= b
			}
			if le {
				return true
			}
			if ge && m.yesno {
				if e.at[i] >= 0 {
					list[e.at[i]].pc = -1
				}
				continue
			}
			e.vec[w], e.at[w] = e.vec[i], e.at[i]
			w++
		}
		e.n = w
		if w < domCap {
			e.vec[w], e.at[w] = t.cnt, -1
			e.n++
			m.domEnt, m.domSlot = ei, w
			return false
		}
	}
	_, dup := m.seenCnt.insert(&exact, depth)
	return dup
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
	marks := m.startMarks(s)
	defer m.releaseIDs()
	for pos <= len(s) {
		var caps []int
		var ok bool
		var err *Error
		if marks != nil {
			at := nextMark(marks, pos)
			if at < 0 {
				break
			}
			m.anchor, m.live = true, m.back
			caps, ok, err = m.run(s, at, groups, false)
			m.anchor, m.live = false, nil
		} else {
			caps, ok, err = m.run(s, pos, groups, false)
		}
		if err != nil {
			return nil, err
		}
		if !ok {
			if marks != nil {
				panic("exec: a marked start has no match") // mapa i tor z pozycjami muszą się zgadzać
			}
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
