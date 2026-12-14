package prog

import (
	"encoding/binary"
	"slices"

	"github.com/polestorm/goregexgo/internal/charset"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// MaxClasses to największa liczba klas znaków, dla której program dostaje tablicę klas.
const MaxClasses = 512

// Classes dzieli wszystkie znaki na klasy równoważności programu: dwa znaki tej samej klasy należą do tych
// samych zbiorów wszystkich instrukcji InstChar, więc program nie może ich odróżnić. Automat z tablicą przejść
// (internal/exec, dfa.go) indeksuje nią przejścia.
type Classes struct {
	// N to liczba klas; numer N oznacza koniec napisu.
	N int
	// NL to klasa znaku #xA, gdy program ma kotwice wiersza (wtedy #xA jest w klasie sam), inaczej -1.
	NL     int
	ascii  [128]uint16
	bounds []rune   // początki kolejnych przedziałów znaków od 128 wzwyż, rosnąco; bounds[0] to 128
	class  []uint16 // klasa przedziału
	member [][]uint64
}

// Of podaje klasę znaku.
func (c *Classes) Of(r rune) int {
	if r < 128 {
		return int(c.ascii[r])
	}
	lo, hi := 0, len(c.bounds)
	for hi-lo > 1 {
		mid := int(uint(lo+hi) >> 1)
		if c.bounds[mid] <= r {
			lo = mid
		} else {
			hi = mid
		}
	}
	return int(c.class[lo])
}

// ASCII podaje klasę znaku poniżej 128.
func (c *Classes) ASCII(b byte) int { return int(c.ascii[b]) }

// Has mówi, czy zbiór o numerze set (Inst.CSet) zawiera znaki klasy class.
func (c *Classes) Has(set int32, class int) bool {
	return c.member[set][class>>6]&(1<<(uint(class)&63)) != 0
}

// classify liczy klasy znaków programu i wpisuje numery zbiorów do instrukcji. Zwraca nil, gdy klas jest
// więcej niż MaxClasses albo praca byłaby za duża.
func classify(insts []Inst) *Classes {
	type ident struct {
		p *charset.Range
		n int
	}
	var sets []charset.Set
	var byContent map[string]int32
	var last ident
	lastSet := int32(-1)
	lines := false
	var key []byte
	for i := range insts {
		in := &insts[i]
		switch in.Op {
		case InstAssert:
			if op := syntax.Op(in.Arg); op == syntax.OpBeginLine || op == syntax.OpEndLine {
				lines = true
			}
		case InstChar:
			// Kopie ciała licznika dzielą ten sam zbiór, więc najpierw tożsamość ostatnio widzianego, potem treść.
			var id ident
			if len(in.Set) > 0 {
				id = ident{&in.Set[0], len(in.Set)}
			}
			if id != last || lastSet < 0 {
				last = id
				lastSet = -1
				for k, s := range sets {
					if slices.Equal(s, in.Set) {
						lastSet = int32(k)
						break
					}
					if k == 32 {
						break
					}
				}
				if lastSet < 0 {
					key = key[:0]
					for _, r := range in.Set {
						key = binary.LittleEndian.AppendUint32(key, uint32(r.Lo))
						key = binary.LittleEndian.AppendUint32(key, uint32(r.Hi))
					}
					k, ok := byContent[string(key)]
					if !ok {
						k = int32(len(sets))
						sets = append(sets, in.Set)
						if byContent == nil {
							byContent = map[string]int32{}
						}
						byContent[string(key)] = k
					}
					lastSet = k
				}
			}
			k := lastSet
			in.CSet = k
		}
	}
	points := []rune{0, 128}
	if lines {
		points = append(points, '\n', '\n'+1)
	}
	for _, s := range sets {
		for _, r := range s {
			points = append(points, r.Lo, r.Hi+1)
		}
	}
	slices.Sort(points)
	points = slices.Compact(points)
	if int64(len(points))*int64(len(sets)) > 1<<24 {
		return nil
	}
	// Podział przedziałów na klasy przez kolejne zbiory: klasa po zbiorze k to para (klasa przed, czy w zbiorze).
	class := make([]uint16, len(points))
	n := 1
	in := make([]bool, len(points))
	ids := make([]int32, 0, 64)
	refine := func() bool {
		// Nowa klasa to para (stara klasa, czy w zbiorze), numerowana w kolejności pierwszego wystąpienia.
		ids = ids[:0]
		for range 2 * n {
			ids = append(ids, -1)
		}
		next := int32(0)
		for i := range class {
			p := 2 * int(class[i])
			if in[i] {
				p++
			}
			if ids[p] < 0 {
				ids[p] = next
				next++
			}
			class[i] = uint16(ids[p])
		}
		n = int(next)
		return n <= MaxClasses
	}
	mark := func(s charset.Set) {
		clear(in)
		i := 0
		for _, r := range s {
			for i < len(points) && points[i] < r.Lo {
				i++
			}
			for i < len(points) && points[i] <= r.Hi {
				in[i] = true
				i++
			}
		}
	}
	for _, s := range sets {
		mark(s)
		if !refine() {
			return nil
		}
	}
	c := &Classes{NL: -1}
	if lines {
		mark(charset.Of('\n'))
		if !refine() {
			return nil
		}
	}
	c.N = n
	words := (n + 1 + 63) / 64
	c.member = make([][]uint64, len(sets))
	for k, s := range sets {
		mark(s)
		c.member[k] = make([]uint64, words)
		for i, yes := range in {
			if yes {
				c.member[k][class[i]>>6] |= 1 << (uint(class[i]) & 63)
			}
		}
	}
	for i, p := range points {
		if p >= 128 {
			c.bounds = append(c.bounds, p)
			c.class = append(c.class, class[i])
			continue
		}
		end := rune(128)
		if i+1 < len(points) {
			end = min(end, points[i+1])
		}
		for ch := p; ch < end; ch++ {
			c.ascii[ch] = class[i]
		}
	}
	if lines {
		c.NL = int(c.ascii['\n'])
	}
	return c
}
