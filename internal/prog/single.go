package prog

import (
	"sync"

	"github.com/polestorm/goregexgo/internal/syntax"
)

// Single to tablica przejść programu jednoznacznego: takiego, w którym po każdym znaku najwyżej jedna
// instrukcja InstChar przyjmuje następny znak. Dopasowanie od danej pozycji ma wtedy jeden wątek i jeden komplet
// pozycji grup, więc nie trzeba list wątków ani kopiowania pozycji (internal/exec, single.go; ADR 0008).
//
// Stan to miejsce w programie po zużyciu znaku (albo start), a jego numer to początek wiersza w Next.
// Przejścia o pierwszeństwie niższym niż dopasowanie (leniwy licznik na końcu wyrażenia) nie trafiają do
// tablicy, bo dopasowanie z nimi wygrywa.
//
// Kotwice rozstrzyga budowa tablicy: to, co jest przed pozycją (początek napisu, #xA, inny znak), należy do
// stanu, a to, co jest za nią, do kolumny. Dopasowanie może więc zależeć od następnego znaku i ma trzy kolumny.
type Single struct {
	Classes *Classes
	// Anchored: program ma kotwice. Bez nich wszystkie Starts są zerem, a dopasowanie ma jedną kolumnę.
	Anchored bool
	// Starts to stan początkowy dla tego, co jest przed pozycją startu: SingleOther, SingleNL, SingleText.
	Starts [3]int32
	// Width to długość wiersza: liczba klas i kolumny dopasowania na końcu, od kolumny Classes.N. Z kotwicami
	// są trzy, dla tego, co jest za pozycją: N+SingleOther, N+SingleNL, N+SingleText (koniec napisu).
	Width int
	// Next: stan × klasa. Wartość nieujemna to następny stan, SingleDead brak przejścia, a mniejsza od
	// SingleDead przejście z zapisem pozycji: Edges[SingleDead-1-wartość]. Kolumny dopasowania mają SingleDead,
	// gdy stan nie kończy dopasowania, a w przeciwnym razie numer zapisu w Finals.
	Next   []int32
	Edges  []SingleEdge
	Finals [][]int32
}

// SingleEdge to przejście, które przed zużyciem znaku zapisuje bieżącą pozycję w miejscach Saves.
type SingleEdge struct {
	To    int32
	Saves []int32
}

// SingleDead: patrz Single.Next.
const SingleDead = -1

// Otoczenie pozycji w programie z kotwicami: patrz Single.Starts i Single.Width.
const (
	SingleOther = iota // zwykły znak
	SingleNL           // znak #xA
	SingleText         // początek albo koniec napisu
)

const (
	maxSingleCells = 1 << 14 // komórki tablicy (64 KB)
	maxSingleWork  = 1 << 16 // instrukcje odwiedzone przy budowie
)

// lazySingle buduje tablicę przy pierwszym pytaniu o pozycje: wyrażenie używane tylko do pytania „czy pasuje”
// za nią nie płaci.
type lazySingle struct {
	once  sync.Once
	table *Single
}

// Single podaje tablicę programu jednoznacznego albo nil, gdy program taki nie jest: ma liczniki, odwołania,
// pasuje do napisu pustego (także dzięki kotwicy), ma wybór między wątkami albo tablica byłaby za duża.
func (p *Prog) Single() *Single {
	if p.single == nil || p.Classes == nil || p.First == nil || p.Counters > 0 || p.Backtrack {
		return nil
	}
	p.single.once.Do(func() { p.single.table = buildSingle(p) })
	return p.single.table
}

func buildSingle(p *Prog) *Single {
	s := &Single{Classes: p.Classes, Width: p.Classes.N + 1}
	for i := range p.Insts {
		if p.Insts[i].Op == InstAssert {
			s.Anchored, s.Width = true, p.Classes.N+3
			break
		}
	}
	type place struct {
		pc     int32
		before uint8
	}
	row := map[place]int32{}
	var places []place
	state := func(pl place) int32 {
		if st, ok := row[pl]; ok {
			return st
		}
		st := int32(len(places) * s.Width)
		row[pl] = st
		places = append(places, pl)
		for range s.Width {
			s.Next = append(s.Next, SingleDead)
		}
		return st
	}
	b := singleBuilder{p: p, s: s, seen: make([]int, len(p.Insts))}
	s.Starts[SingleOther] = state(place{p.Start, SingleOther})
	if s.Anchored {
		s.Starts[SingleNL] = state(place{p.Start, SingleNL})
		s.Starts[SingleText] = state(place{p.Start, SingleText})
	}
	for i := 0; i < len(places); i++ {
		from, st := places[i], i*s.Width
		for after := range uint8(s.Width - p.Classes.N) {
			to := func(pc int32) int32 { return state(place{pc, after}) }
			if !b.closure(from.pc, st, from.before, after, to) || len(s.Next) > maxSingleCells {
				return nil
			}
		}
	}
	return s
}

type singleBuilder struct {
	p     *Prog
	s     *Single
	seen  []int // numer domknięcia, które ostatnio odwiedziło instrukcję
	gen   int
	work  int
	stack []singlePath
}

type singlePath struct {
	pc    int32
	saves []int32
}

// closure wypełnia w wierszu st komórki dla jednego rodzaju tego, co jest za pozycją: kolumnę dopasowania
// i klasy znaków tego rodzaju (bez kotwic jest jeden rodzaj i wszystkie klasy). Zwraca false, gdy program nie
// jest jednoznaczny albo tablica jest za droga.
func (b *singleBuilder) closure(pc int32, st int, before, after uint8, state func(pc int32) int32) bool {
	p, s := b.p, b.s
	b.gen++
	b.stack = append(b.stack[:0], singlePath{pc: pc})
	for len(b.stack) > 0 {
		t := b.stack[len(b.stack)-1]
		b.stack = b.stack[:len(b.stack)-1]
		if b.seen[t.pc] == b.gen {
			continue // ta sama instrukcja drogą o niższym pierwszeństwie
		}
		b.seen[t.pc] = b.gen
		if b.work++; b.work > maxSingleWork {
			return false
		}
		in := &p.Insts[t.pc]
		switch in.Op {
		case InstJmp:
			b.stack = append(b.stack, singlePath{in.Out, t.saves})
		case InstSplit:
			b.stack = append(b.stack, singlePath{in.Arg, t.saves}, singlePath{in.Out, t.saves})
		case InstSave:
			// Kopia, bo drogi z jednego rozgałęzienia dzielą początek listy.
			saves := append(t.saves[:len(t.saves):len(t.saves)], in.Arg)
			b.stack = append(b.stack, singlePath{in.Out, saves})
		case InstAssert:
			if anchorHolds(syntax.Op(in.Arg), before, after) {
				b.stack = append(b.stack, singlePath{in.Out, t.saves})
			}
		case InstMatch:
			s.Next[st+p.Classes.N+int(after)] = int32(len(s.Finals))
			s.Finals = append(s.Finals, t.saves)
			return true // reszta ma niższe pierwszeństwo niż dopasowanie
		case InstChar:
			to := int32(SingleDead)
			for c := range p.Classes.N {
				if !p.Classes.Has(in.CSet, c) || s.Anchored && (after == SingleText || (c == p.Classes.NL) != (after == SingleNL)) {
					continue
				}
				if to == SingleDead {
					to = state(in.Out)
					if len(t.saves) > 0 {
						s.Edges = append(s.Edges, SingleEdge{to, t.saves})
						to = SingleDead - int32(len(s.Edges))
					}
				}
				if b.work++; s.Next[st+c] != SingleDead || b.work > maxSingleWork {
					return false // dwa wątki na ten sam znak
				}
				s.Next[st+c] = to
			}
		default:
			return false
		}
	}
	return true
}

// anchorHolds mówi, czy kotwica jest spełniona między tym, co jest przed pozycją, a tym, co jest za nią; to
// samo co holds w internal/exec. #xA w programie bez kotwic wiersza jest zwykłym znakiem: żadna z pozostałych
// kotwic go nie odróżnia.
func anchorHolds(op syntax.Op, before, after uint8) bool {
	switch op {
	case syntax.OpBeginText:
		return before == SingleText
	case syntax.OpEndText:
		return after == SingleText
	case syntax.OpBeginLine:
		return before == SingleText || before == SingleNL && after != SingleText
	case syntax.OpEndLine:
		return after == SingleText || after == SingleNL
	}
	return false
}
