package prog

import "sync"

// Single to tablica przejść programu jednoznacznego: takiego, w którym po każdym znaku najwyżej jedna
// instrukcja InstChar przyjmuje następny znak. Dopasowanie od danej pozycji ma wtedy jeden wątek i jeden komplet
// pozycji grup, więc nie trzeba list wątków ani kopiowania pozycji (internal/exec, single.go; ADR 0008).
//
// Stan to miejsce w programie po zużyciu znaku (albo start), a jego numer to początek wiersza w Next.
// Przejścia o pierwszeństwie niższym niż dopasowanie (leniwy licznik na końcu wyrażenia) nie trafiają do
// tablicy, bo dopasowanie z nimi wygrywa.
type Single struct {
	Classes *Classes
	// Width to długość wiersza: liczba klas i kolumna dopasowania na końcu.
	Width int
	// Next: stan × klasa. Wartość nieujemna to następny stan, SingleDead brak przejścia, a mniejsza od
	// SingleDead przejście z zapisem pozycji: Edges[SingleDead-1-wartość]. Kolumna dopasowania ma SingleDead,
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
// kotwice, pasuje do napisu pustego, ma wybór między wątkami albo tablica byłaby za duża.
func (p *Prog) Single() *Single {
	if p.single == nil || p.Classes == nil || p.First == nil || p.Counters > 0 || p.Backtrack {
		return nil
	}
	p.single.once.Do(func() { p.single.table = buildSingle(p) })
	return p.single.table
}

func buildSingle(p *Prog) *Single {
	s := &Single{Classes: p.Classes, Width: p.Classes.N + 1}
	row := map[int32]int32{}
	var pcs []int32
	state := func(pc int32) int32 {
		if st, ok := row[pc]; ok {
			return st
		}
		st := int32(len(pcs) * s.Width)
		row[pc] = st
		pcs = append(pcs, pc)
		for range s.Width {
			s.Next = append(s.Next, SingleDead)
		}
		return st
	}
	type path struct {
		pc    int32
		saves []int32
	}
	seen := make([]int, len(p.Insts))
	var stack []path
	work := 0
	state(p.Start)
	for i := 0; i < len(pcs); i++ {
		st := int32(i * s.Width)
		stack = append(stack[:0], path{pc: pcs[i]})
		for len(stack) > 0 {
			t := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[t.pc] == i+1 {
				continue // ta sama instrukcja drogą o niższym pierwszeństwie
			}
			seen[t.pc] = i + 1
			if work++; work > maxSingleWork {
				return nil
			}
			in := &p.Insts[t.pc]
			switch in.Op {
			case InstJmp:
				stack = append(stack, path{in.Out, t.saves})
			case InstSplit:
				stack = append(stack, path{in.Arg, t.saves}, path{in.Out, t.saves})
			case InstSave:
				// Kopia, bo drogi z jednego rozgałęzienia dzielą początek listy.
				saves := append(t.saves[:len(t.saves):len(t.saves)], in.Arg)
				stack = append(stack, path{in.Out, saves})
			case InstMatch:
				s.Next[st+int32(s.Width)-1] = int32(len(s.Finals))
				s.Finals = append(s.Finals, t.saves)
				stack = stack[:0] // reszta ma niższe pierwszeństwo niż dopasowanie
			case InstChar:
				to := state(in.Out)
				if len(s.Next) > maxSingleCells {
					return nil
				}
				if len(t.saves) > 0 {
					s.Edges = append(s.Edges, SingleEdge{to, t.saves})
					to = SingleDead - int32(len(s.Edges))
				}
				for c := range p.Classes.N {
					if !p.Classes.Has(in.CSet, c) {
						continue
					}
					if work++; s.Next[int(st)+c] != SingleDead || work > maxSingleWork {
						return nil // dwa wątki na ten sam znak
					}
					s.Next[int(st)+c] = to
				}
			default:
				return nil
			}
		}
	}
	return s
}
