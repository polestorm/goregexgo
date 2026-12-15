package prog

import (
	"encoding/binary"
	"math/bits"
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
	// Zbiory o różnej treści, w kolejności pierwszego wystąpienia. Do linearSets szukamy po kolei, dalej
	// w słowniku po treści.
	const linearSets = 32
	sets := make([]*CharSet, 0, 8)
	var byContent map[string]int32
	var key []byte
	content := func(s charset.Set) []byte {
		key = key[:0]
		for _, r := range s {
			key = binary.LittleEndian.AppendUint32(key, uint32(r.Lo))
			key = binary.LittleEndian.AppendUint32(key, uint32(r.Hi))
		}
		return key
	}
	number := func(cs *CharSet) int32 {
		for k, s := range sets[:min(len(sets), linearSets)] {
			if s == cs || s.ASCII == cs.ASCII && slices.Equal(s.Set, cs.Set) {
				return int32(k)
			}
		}
		if len(sets) >= linearSets {
			if k, ok := byContent[string(content(cs.Set))]; ok {
				return k
			}
			if byContent == nil {
				byContent = map[string]int32{}
			}
			byContent[string(key)] = int32(len(sets))
		}
		sets = append(sets, cs)
		return int32(len(sets) - 1)
	}
	var last *CharSet
	lastSet := int32(-1)
	lines := false
	ranges := 0
	for i := range insts {
		in := &insts[i]
		switch in.Op {
		case InstAssert:
			if op := syntax.Op(in.Arg); op == syntax.OpBeginLine || op == syntax.OpEndLine {
				lines = true
			}
		case InstChar:
			if in.Chars != last {
				n := len(sets)
				last, lastSet = in.Chars, number(in.Chars)
				if len(sets) > n {
					ranges += len(in.Chars.Set)
				}
			}
			in.CSet = lastSet
		}
	}
	points := make([]rune, 0, 4+2*ranges)
	points = append(points, 0, 128)
	if lines {
		points = append(points, '\n', '\n'+1)
	}
	for _, s := range sets {
		for _, r := range s.Set {
			points = append(points, r.Lo, r.Hi+1)
		}
	}
	slices.Sort(points)
	points = slices.Compact(points)
	if int64(len(points))*int64(len(sets)) > 1<<24 {
		return nil
	}
	c := &Classes{NL: -1}
	var class []uint16
	if len(sets) < 64 {
		class = c.bySignature(points, sets, lines)
	} else {
		class = c.byRefinement(points, sets, lines)
	}
	if class == nil {
		return nil
	}
	high, _ := slices.BinarySearch(points, 128)
	c.bounds = make([]rune, 0, len(points)-high)
	c.class = make([]uint16, 0, len(points)-high)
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

// members przydziela tablicę member na n klas i podany numer zbiorów.
func (c *Classes) members(n, sets int) {
	c.N = n
	words := (n + 1 + 63) / 64
	all := make([]uint64, words*sets)
	c.member = make([][]uint64, sets)
	for k := range c.member {
		c.member[k] = all[k*words : (k+1)*words : (k+1)*words]
	}
}

// bySignature dzieli przedziały na klasy, gdy zbiorów jest mniej niż 64: podpis przedziału to bity zbiorów, do
// których należy (i bit 63 dla #xA, gdy jest klasą sam), a klasa to numer podpisu w kolejności pierwszego
// wystąpienia. Każdy zbiór odwiedza tylko swoje przedziały.
func (c *Classes) bySignature(points []rune, sets []*CharSet, lines bool) []uint16 {
	sig := make([]uint64, len(points))
	mark := func(s charset.Set, bit uint64) {
		i := 0
		for _, r := range s {
			if i < len(points) && points[i] < r.Lo {
				at, _ := slices.BinarySearch(points[i:], r.Lo)
				i += at
			}
			for i < len(points) && points[i] <= r.Hi {
				sig[i] |= bit
				i++
			}
		}
	}
	for k, s := range sets {
		mark(s.Set, 1<<k)
	}
	if lines {
		mark(charset.Of('\n'), 1<<63)
	}
	class := make([]uint16, len(points))
	distinct := make([]uint64, 0, 32)
	var index map[uint64]int // gdy podpisów jest więcej niż linearSigs
	const linearSigs = 32
	for i, x := range sig {
		k := slices.Index(distinct[:min(len(distinct), linearSigs)], x)
		if k < 0 && index != nil {
			if n, ok := index[x]; ok {
				k = n
			}
		}
		if k < 0 {
			k = len(distinct)
			if k == MaxClasses {
				return nil
			}
			distinct = append(distinct, x)
			if k >= linearSigs {
				if index == nil {
					index = map[uint64]int{}
				}
				index[x] = k
			}
		}
		class[i] = uint16(k)
	}
	c.members(len(distinct), len(sets))
	for id, x := range distinct {
		for x &= 1<<63 - 1; x != 0; x &= x - 1 {
			c.member[bits.TrailingZeros64(x)][id>>6] |= 1 << (uint(id) & 63)
		}
	}
	return class
}

// byRefinement robi to samo dla dowolnej liczby zbiorów.
func (c *Classes) byRefinement(points []rune, sets []*CharSet, lines bool) []uint16 {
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
		mark(s.Set)
		if !refine() {
			return nil
		}
	}
	if lines {
		mark(charset.Of('\n'))
		if !refine() {
			return nil
		}
	}
	c.members(n, len(sets))
	for k, s := range sets {
		mark(s.Set)
		for i, yes := range in {
			if yes {
				c.member[k][class[i]>>6] |= 1 << (uint(class[i]) & 63)
			}
		}
	}
	return class
}
