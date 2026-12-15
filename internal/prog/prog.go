// Package prog kompiluje drzewo wyrażenia (internal/syntax) do programu: tablicy instrukcji automatu
// niedeterministycznego, którą wykonuje internal/exec.
//
// Liczniki (ADR 0002). Licznik x{n,m} powstaje na jeden z dwóch sposobów:
//
//   - przez kopiowanie ciała, gdy ciało nie pasuje do napisu pustego, a kopie są małe (Options.ExpandLimit);
//   - jako pętla z licznikiem w stanie wątku (CntInit, CntLoop, CntInc), bez kopiowania: rozmiar programu nie
//     zależy wtedy od n ani m.
//
// Oba sposoby dają dla ciała, które nie pasuje do napisu pustego, dokładnie te same dopasowania i grupy; testy
// porównują je przez wymuszenie jednego albo drugiego.
package prog

import (
	"fmt"
	"math"

	"github.com/polestorm/goregexgo/internal/charset"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Code to stały kod błędu kompilacji.
type Code string

const (
	// CodeTooLarge: program przekroczyłby limit rozmiaru albo liczniki są zagnieżdżone głębiej niż
	// MaxCounterDepth.
	CodeTooLarge Code = "too-large"
	// CodeTooDeep: drzewo jest zagnieżdżone głębiej niż limit.
	CodeTooDeep Code = "too-deep"
	// CodeInvalidTree: drzewo nie spełnia warunków rdzenia (błąd parsera odmiany, nie użytkownika).
	CodeInvalidTree Code = "invalid-tree"
)

// Error to błąd kompilacji ze stałym kodem.
type Error struct {
	Code    Code
	Message string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// Wartości domyślne limitów: docs/adr/0003-limits.md.
const (
	DefaultMaxProgram  = 1 << 18
	DefaultMaxNesting  = 4096
	DefaultExpandLimit = 2048
)

// MaxCounterDepth to największe zagnieżdżenie pętli z licznikiem w stanie wątku (tor bez nawrotów).
const MaxCounterDepth = 8

// maxBacktrackCounterDepth to największe zagnieżdżenie pętli z licznikiem w programie dla toru z nawrotami:
// liczniki nie są tam częścią klucza stanu, więc granicą jest tylko rozmiar pola Slot.
const maxBacktrackCounterDepth = 255

// Options ustawia limity kompilacji. Zero oznacza wartość domyślną, wartość ujemna brak limitu.
type Options struct {
	// MaxProgram ogranicza liczbę instrukcji.
	MaxProgram int
	// MaxNesting ogranicza zagnieżdżenie węzłów drzewa.
	MaxNesting int
	// ExpandLimit to największa liczba instrukcji, jaką wolno wydać na kopie ciała jednego licznika; większe
	// liczniki dostają pętlę z licznikiem. Wartość ujemna: nigdy nie kopiować.
	ExpandLimit int
	// Backtrack wymusza program dla toru z nawrotami także dla drzewa bez odwołań wstecznych (testy zgodności
	// torów). Drzewo z odwołaniem dostaje taki program zawsze.
	Backtrack bool
}

// InstOp to rodzaj instrukcji.
type InstOp uint8

const (
	// InstChar: jeden znak ze zbioru Set, dalej Out.
	InstChar InstOp = iota
	// InstMatch: dopasowanie.
	InstMatch
	// InstJmp: dalej Out.
	InstJmp
	// InstSplit: dalej Out (pierwszeństwo) albo Arg.
	InstSplit
	// InstSave: zapisz pozycję w polu Arg tablicy grup, dalej Out.
	InstSave
	// InstAssert: warunek Arg (rodzaj węzła kotwicy z pakietu syntax), dalej Out.
	InstAssert
	// InstCntInit: wyzeruj licznik Slot, dalej Out (zawsze InstCntLoop).
	InstCntInit
	// InstCntLoop: decyzja pętli z licznikiem Slot: kolejne powtórzenie (Out), gdy licznik jest mniejszy od
	// Max, albo wyjście (Arg), gdy osiągnął Min. Lazy odwraca pierwszeństwo.
	InstCntLoop
	// InstCntInc: koniec powtórzenia: zwiększ licznik Slot, dalej Out (InstCntLoop).
	InstCntInc
	// InstBackref: ciąg znaków ostatnio dopasowany przez grupę Arg (Fold: bez rozróżniania wielkości liter),
	// dalej Out. Tylko w programie dla toru z nawrotami.
	InstBackref
)

// Inst to instrukcja programu.
type Inst struct {
	Op   InstOp
	Lazy bool
	// Free (InstCntInc): ciało pętli pasuje do napisu pustego na każdej pozycji, więc po jednym pustym
	// powtórzeniu obowiązkowym pozostałe obowiązkowe można uznać za wykonane.
	Free     bool
	Fold     bool  // InstBackref
	Slot     uint8 // numer licznika: głębokość zagnieżdżenia pętli z licznikiem
	Depth    uint8 // ile liczników należy do stanu wątku w tej instrukcji
	Out, Arg int32
	Min, Max int32    // InstCntLoop, InstCntInc; Max równe -1: bez górnej granicy
	CSet     int32    // InstChar: numer zbioru w Prog.Classes
	Chars    *CharSet // InstChar; kopie ciała licznika dzielą jeden zbiór
}

// CharSet to zbiór znaków instrukcji InstChar.
type CharSet struct {
	Set   charset.Set
	ASCII [2]uint64 // zbiór Set dla znaków poniżej 128
}

func newCharSet(set charset.Set) CharSet {
	s := CharSet{Set: set}
	for _, r := range set {
		if r.Lo >= 128 {
			break // przedziały są posortowane
		}
		lo, hi := uint(max(r.Lo, 0)), uint(min(r.Hi, 127))
		if lo < 64 {
			s.ASCII[0] |= ^uint64(0) << lo & (^uint64(0) >> (63 - min(hi, 63)))
		}
		if hi >= 64 {
			s.ASCII[1] |= ^uint64(0) << (max(lo, 64) - 64) & (^uint64(0) >> (127 - hi))
		}
	}
	return s
}

// Matches mówi, czy instrukcja InstChar przyjmuje znak c.
func (i *Inst) Matches(c rune) bool {
	if c < 128 {
		return i.Chars.ASCII[c>>6]&(1<<(uint(c)&63)) != 0
	}
	return i.Chars.Set.Contains(c)
}

// Prog to skompilowane wyrażenie.
type Prog struct {
	Insts     []Inst
	Start     int32
	NumGroups int
	// Counters to liczba liczników w stanie wątku (największe zagnieżdżenie pętli z licznikiem).
	Counters int
	// Cost ogranicza z góry liczbę stanów (instrukcja i wartości liczników), czyli rozmiar programu, jaki
	// dałoby skopiowanie wszystkich liczników; czas dopasowania jest O(długość napisu × min(Cost, limit
	// stanów)). Do stanu należy też poziom najbardziej zewnętrznej pętli, której bieżące powtórzenie niczego
	// jeszcze nie zużyło, stąd mnożnik Counters+1. Nasycany na saturated.
	Cost int64
	// MinLen to najmniejsza liczba znaków dopasowania (nasycana).
	MinLen int64
	// Backtrack: program wykonuje tor z nawrotami (ADR 0004): ma odwołanie wsteczne albo wymuszono to opcją.
	// Każda pętla, której ciało pasuje do napisu pustego, jest pętlą z licznikiem, więc tor kończy się bez
	// usuwania powtórzonych stanów.
	Backtrack bool
	// Classes to klasy znaków programu bez liczników i bez nawrotów; nil, gdy program ich nie ma.
	Classes *Classes
	// First opisuje początek dopasowania; nil, gdy program pasuje do napisu pustego albo idzie torem z nawrotami.
	First *First
	// Required to napisy (UTF-8, najwyżej maxRequiredLen bajtów każdy), z których każdy występuje w każdym
	// dopasowaniu: napis bez któregoś z nich nie pasuje i nie trzeba go czytać znak po znaku. Od najlepszego.
	Required []string
	single   *lazySingle // patrz Single
}

// maxClassCounter to największa wartość licznika, przy której program z licznikami dostaje klasy znaków,
// czyli automat z tablicą przejść: liczniki należą wtedy do stanu automatu i duże mnożyłyby stany bez końca.
const maxClassCounter = 256

func smallCounters(insts []Inst) bool {
	for i := range insts {
		if in := &insts[i]; in.Op == InstCntLoop && max(in.Min, in.Max) > maxClassCounter {
			return false
		}
	}
	return true
}

const saturated = int64(1) << 62

func satAdd(a, b int64) int64 {
	if a+b >= saturated {
		return saturated
	}
	return a + b
}

func satMul(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	if a >= saturated/b {
		return saturated
	}
	return a * b
}

type info struct {
	size     int64 // liczba instrukcji przy wybranym sposobie kompilacji
	cost     int64 // liczba instrukcji przy kopiowaniu wszystkich liczników
	minLen   int64
	nullable bool
	// free: pasuje do napisu pustego na każdej pozycji, czyli ma pustą ścieżkę bez kotwic.
	free    bool
	counter bool // OpRepeat: pętla z licznikiem zamiast kopii
}

type compiler struct {
	opts Options
	// counters: liczniki wydawane jako pętla z licznikiem; wartość mówi, czy ciało pasuje do napisu pustego
	// na każdej pozycji.
	counters map[*syntax.Node]bool
	insts    []Inst
	groups   int
	cdepth   int // największe zagnieżdżenie pętli z licznikiem
	cdepth0  int // zagnieżdżenie w miejscu, które właśnie wydajemy

	backtrack bool
	maxRef    int // największy numer grupy w odwołaniu wstecznym

	// recent pamięta zbiory ostatnio wydanych węzłów znaku, żeby kopie ciała licznika dzieliły jeden.
	recent [4]struct {
		node  *syntax.Node
		chars *CharSet
	}
	recentAt int
	sets     []CharSet // blok zbiorów
}

func (c *compiler) chars(n *syntax.Node) *CharSet {
	for i := range c.recent {
		if c.recent[i].node == n {
			return c.recent[i].chars
		}
	}
	if len(c.sets) == cap(c.sets) {
		c.sets = make([]CharSet, 0, min(max(2*cap(c.sets), 4), 64))
	}
	c.sets = append(c.sets, newCharSet(n.Set))
	s := &c.sets[len(c.sets)-1]
	r := &c.recent[c.recentAt%len(c.recent)]
	r.node, r.chars = n, s
	c.recentAt++
	return s
}

func (c *compiler) isCounter(n *syntax.Node) bool {
	_, ok := c.counters[n]
	return ok
}

// hasBackref szuka odwołania wstecznego bez rekurencji (drzewo nie jest jeszcze sprawdzone).
func hasBackref(root *syntax.Node) bool {
	var buf [64]*syntax.Node
	stack := append(buf[:0], root)
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n == nil {
			continue
		}
		if n.Op == syntax.OpBackref {
			return true
		}
		stack = append(stack, n.Sub...)
	}
	return false
}

func limit(v, def int) int {
	switch {
	case v == 0:
		return def
	case v < 0:
		return math.MaxInt
	}
	return v
}

// Compile kompiluje drzewo. Drzewa nie zmienia.
func Compile(root *syntax.Node, opts Options) (*Prog, *Error) {
	c := &compiler{opts: Options{
		MaxProgram:  limit(opts.MaxProgram, DefaultMaxProgram),
		MaxNesting:  limit(opts.MaxNesting, DefaultMaxNesting),
		ExpandLimit: opts.ExpandLimit,
	}, backtrack: opts.Backtrack || hasBackref(root)}
	switch {
	case c.opts.ExpandLimit == 0:
		c.opts.ExpandLimit = DefaultExpandLimit
	case c.opts.ExpandLimit < 0:
		c.opts.ExpandLimit = 0
	}
	in, err := c.analyze(root, 1, 0)
	if err != nil {
		return nil, err
	}
	if c.maxRef > c.groups {
		return nil, &Error{CodeInvalidTree, fmt.Sprintf("a back-reference names group %d of %d", c.maxRef, c.groups)}
	}
	if in.size+1 > int64(c.opts.MaxProgram) {
		return nil, &Error{CodeTooLarge, fmt.Sprintf("the regular expression needs %s instructions, the limit is %d", count(in.size+1), c.opts.MaxProgram)}
	}
	c.insts = make([]Inst, 0, in.size+1)
	f := c.emit(root)
	match := c.inst(InstMatch)
	c.patch(f.outs, match)
	p := &Prog{Insts: c.insts, Start: f.start, NumGroups: c.groups, Counters: c.cdepth, Cost: satMul(satAdd(in.cost, 1), int64(c.cdepth+1)), MinLen: in.minLen, Backtrack: c.backtrack}
	if !p.Backtrack && smallCounters(p.Insts) {
		p.Classes = classify(p.Insts)
	}
	if !p.Backtrack {
		p.First = first(p)
	}
	p.Required = requiredStrings(root)
	p.single = &lazySingle{}
	return p, nil
}

func count(n int64) string {
	if n >= saturated {
		return "more than 2^62"
	}
	return fmt.Sprint(n)
}

// analyze sprawdza poddrzewo i liczy jego rozmiar, koszt, najmniejszą długość dopasowania i to, czy pasuje do
// napisu pustego. depth to zagnieżdżenie węzła, cdepth zagnieżdżenie pętli z licznikiem.
func (c *compiler) analyze(n *syntax.Node, depth, cdepth int) (info, *Error) {
	if n == nil {
		return info{}, &Error{CodeInvalidTree, "a node is missing"}
	}
	if depth > c.opts.MaxNesting {
		return info{}, &Error{CodeTooDeep, fmt.Sprintf("the regular expression is nested more than %d levels deep", c.opts.MaxNesting)}
	}
	var in info
	switch n.Op {
	case syntax.OpEmpty:
		in = info{size: 1, cost: 1, nullable: true, free: true}
	case syntax.OpChar:
		if !n.Set.IsNormal() {
			return info{}, &Error{CodeInvalidTree, "a character set is not normalized"}
		}
		in = info{size: 1, cost: 1, minLen: 1}
	case syntax.OpBeginText, syntax.OpEndText, syntax.OpBeginLine, syntax.OpEndLine:
		in = info{size: 1, cost: 1, nullable: true}
	case syntax.OpBackref:
		if n.Index < 1 || n.Index > c.opts.MaxProgram {
			return info{}, &Error{CodeInvalidTree, "a back-reference is malformed"}
		}
		c.maxRef = max(c.maxRef, n.Index)
		// Odwołanie może dopasować napis pusty (grupa pusta albo taka, która nie brała udziału), ale nie
		// wszędzie, więc nie jest „free”.
		in = info{size: 1, cost: 1, nullable: true}
	case syntax.OpConcat:
		in.nullable, in.free = true, true
		for _, sub := range n.Sub {
			s, err := c.analyze(sub, depth+1, cdepth)
			if err != nil {
				return info{}, err
			}
			in.size, in.cost, in.minLen = satAdd(in.size, s.size), satAdd(in.cost, s.cost), satAdd(in.minLen, s.minLen)
			in.nullable, in.free = in.nullable && s.nullable, in.free && s.free
		}
		if len(n.Sub) == 0 {
			in.size, in.cost = 1, 1
		}
	case syntax.OpAlternate:
		if len(n.Sub) == 0 {
			return info{}, &Error{CodeInvalidTree, "an alternation has no branches"}
		}
		in.minLen = saturated
		for _, sub := range n.Sub {
			s, err := c.analyze(sub, depth+1, cdepth)
			if err != nil {
				return info{}, err
			}
			in.size, in.cost, in.minLen = satAdd(in.size, s.size), satAdd(in.cost, s.cost), min(in.minLen, s.minLen)
			in.nullable, in.free = in.nullable || s.nullable, in.free || s.free
		}
		extra := int64(len(n.Sub) - 1)
		in.size, in.cost = satAdd(in.size, extra), satAdd(in.cost, extra)
	case syntax.OpGroup:
		if len(n.Sub) != 1 || n.Index < 1 || n.Index > c.opts.MaxProgram {
			return info{}, &Error{CodeInvalidTree, "a group is malformed"}
		}
		s, err := c.analyze(n.Sub[0], depth+1, cdepth)
		if err != nil {
			return info{}, err
		}
		in = s
		in.size, in.cost = satAdd(s.size, 2), satAdd(s.cost, 2)
		// Grupa liczy się także wtedy, gdy jej kod nie powstanie (licznik {0}).
		c.groups = max(c.groups, n.Index)
	case syntax.OpRepeat:
		if len(n.Sub) != 1 || n.Min < 0 || n.Min > syntax.MaxRepeat || n.Max < syntax.Unbounded || n.Max > syntax.MaxRepeat ||
			(n.Max != syntax.Unbounded && n.Max < n.Min) {
			return info{}, &Error{CodeInvalidTree, "a quantifier is malformed"}
		}
		// Najpierw bez założenia o liczniku; jeśli licznik okaże się potrzebny, ciało analizujemy ponownie
		// o poziom głębiej. Wynik dla ciała jest ten sam poza kontrolą głębokości liczników.
		s, err := c.analyze(n.Sub[0], depth+1, cdepth)
		if err != nil {
			return info{}, err
		}
		lo, hi := int64(n.Min), int64(n.Max)
		copies := hi
		if n.Max == syntax.Unbounded {
			copies = max(lo, 1)
		}
		in.minLen = satMul(s.minLen, lo)
		in.nullable, in.free = s.nullable || lo == 0, s.free || lo == 0
		// Stanów pętli z licznikiem jest najwyżej tyle: trzy instrukcje pętli i ciało dla każdej wartości
		// licznika (od zera do największej) oraz dla wartości „tylko wyjście”.
		in.cost = satAdd(satMul(satAdd(s.cost, 3), satAdd(copies, 2)), 3)
		switch {
		case n.Max == 0:
			in.size, in.cost, in.nullable, in.free = 1, 1, true, true
		case n.Min == 1 && n.Max == 1:
			in.size = s.size
		case n.Min == 0 && n.Max == 1:
			in.size = satAdd(s.size, 1)
		case n.Min <= 1 && n.Max == syntax.Unbounded && !s.nullable:
			// Pętla o ciele, które pasuje do napisu pustego, dostaje licznik (niżej) także dla * i +: reguły
			// pustych powtórzeń są wtedy jedne dla wszystkich pętli i dla obu torów (ADR 0004).
			in.size = satAdd(s.size, 1)
		default:
			// Kopie: n ciał i (m−n) ciał z rozgałęzieniem, albo n ciał i jedno rozgałęzienie.
			copied := satAdd(satMul(s.size, copies), max(copies-lo, 1))
			if !s.nullable && copied <= int64(c.opts.ExpandLimit) {
				in.size = copied
				break
			}
			limit := MaxCounterDepth
			if c.backtrack {
				limit = maxBacktrackCounterDepth
			}
			if cdepth == limit {
				return info{}, &Error{CodeTooLarge, fmt.Sprintf("large quantifiers are nested more than %d levels deep", limit)}
			}
			if s, err = c.analyze(n.Sub[0], depth+1, cdepth+1); err != nil {
				return info{}, err
			}
			in.counter = true
			if c.counters == nil {
				c.counters = map[*syntax.Node]bool{}
			}
			c.counters[n] = s.free
			in.size = satAdd(s.size, 3)
		}
	default:
		return info{}, &Error{CodeInvalidTree, fmt.Sprintf("unknown node kind %d", n.Op)}
	}
	return in, nil
}

// frag to fragment programu: początek i lista pól, które trzeba jeszcze skierować na ciąg dalszy.
type frag struct {
	start int32
	outs  outs
}

// outs to lista pól do skierowania, zapisana w samych tych polach: pole trzyma następny element listy, więc
// lista nie zajmuje osobnej pamięci, a łączenie dwóch list to jeden zapis. Element to numer instrukcji << 1,
// plus 1 dla pola Arg; endOuts kończy listę. Każde pole należy do najwyżej jednej listy.
type outs struct{ head, tail int32 }

const endOuts = -1

// one daje listę jednego pola.
func (c *compiler) one(o int32) outs {
	*c.field(o) = endOuts
	return outs{o, o}
}

// none to lista pusta.
func none() outs { return outs{endOuts, endOuts} }

func (c *compiler) field(o int32) *int32 {
	if o&1 == 0 {
		return &c.insts[o>>1].Out
	}
	return &c.insts[o>>1].Arg
}

func (c *compiler) join(a, b outs) outs {
	if a.head == endOuts {
		return b
	}
	if b.head == endOuts {
		return a
	}
	*c.field(a.tail) = b.head
	return outs{a.head, b.tail}
}

func (c *compiler) inst(op InstOp) int32 {
	c.insts = append(c.insts, Inst{Op: op, Depth: uint8(c.cdepth0)})
	return int32(len(c.insts) - 1)
}

func (c *compiler) patch(l outs, target int32) {
	for o := l.head; o != endOuts; {
		f := c.field(o)
		o, *f = *f, target
	}
}

func out(pc int32) int32 { return pc << 1 }
func arg(pc int32) int32 { return pc<<1 | 1 }

func (c *compiler) emit(n *syntax.Node) frag {
	switch n.Op {
	case syntax.OpChar:
		pc := c.inst(InstChar)
		c.insts[pc].Chars = c.chars(n)
		return frag{pc, c.one(out(pc))}
	case syntax.OpBeginText, syntax.OpEndText, syntax.OpBeginLine, syntax.OpEndLine:
		pc := c.inst(InstAssert)
		c.insts[pc].Arg = int32(n.Op)
		return frag{pc, c.one(out(pc))}
	case syntax.OpConcat:
		if len(n.Sub) == 0 {
			break
		}
		f := c.emit(n.Sub[0])
		for _, sub := range n.Sub[1:] {
			g := c.emit(sub)
			c.patch(f.outs, g.start)
			f.outs = g.outs
		}
		return f
	case syntax.OpAlternate:
		f := frag{outs: none()}
		prev := int32(-1)
		link := func(target int32) {
			if prev < 0 {
				f.start = target
			} else {
				c.insts[prev].Arg = target
			}
		}
		for i, sub := range n.Sub {
			if i == len(n.Sub)-1 {
				g := c.emit(sub)
				link(g.start)
				f.outs = c.join(f.outs, g.outs)
				break
			}
			sp := c.inst(InstSplit)
			link(sp)
			g := c.emit(sub)
			c.insts[sp].Out = g.start
			f.outs = c.join(f.outs, g.outs)
			prev = sp
		}
		return f
	case syntax.OpGroup:
		open := c.inst(InstSave)
		c.insts[open].Arg = int32(2 * n.Index)
		g := c.emit(n.Sub[0])
		c.insts[open].Out = g.start
		closing := c.inst(InstSave)
		c.insts[closing].Arg = int32(2*n.Index + 1)
		c.patch(g.outs, closing)
		return frag{open, c.one(out(closing))}
	case syntax.OpRepeat:
		return c.emitRepeat(n)
	case syntax.OpBackref:
		pc := c.inst(InstBackref)
		c.insts[pc].Arg, c.insts[pc].Fold = int32(n.Index), n.Fold
		return frag{pc, c.one(out(pc))}
	}
	pc := c.inst(InstJmp) // OpEmpty i pusta konkatenacja
	return frag{pc, c.one(out(pc))}
}

// split wydaje rozgałęzienie między ciałem a wyjściem z pętli: zachłanne woli ciało, leniwe wyjście. Zwraca
// numer instrukcji, pole do skierowania na ciało i pole wyjścia.
func (c *compiler) split(lazy bool) (pc, body, exit int32) {
	pc = c.inst(InstSplit)
	if lazy {
		return pc, arg(pc), out(pc)
	}
	return pc, out(pc), arg(pc)
}

func (c *compiler) emitRepeat(n *syntax.Node) frag {
	body := n.Sub[0]
	switch {
	case n.Max == 0:
		pc := c.inst(InstJmp)
		return frag{pc, c.one(out(pc))}
	case n.Min == 1 && n.Max == 1:
		return c.emit(body)
	case n.Min == 0 && n.Max == 1:
		sp, toBody, exit := c.split(n.Lazy)
		g := c.emit(body)
		*c.field(toBody) = g.start
		return frag{sp, c.join(g.outs, c.one(exit))}
	case c.isCounter(n):
		// niżej
	case n.Min == 0 && n.Max == syntax.Unbounded:
		sp, toBody, exit := c.split(n.Lazy)
		g := c.emit(body)
		*c.field(toBody) = g.start
		c.patch(g.outs, sp)
		return frag{sp, c.one(exit)}
	case n.Min == 1 && n.Max == syntax.Unbounded:
		return c.emitPlus(n)
	}
	if c.isCounter(n) {
		slot := c.cdepth0
		init := c.inst(InstCntInit)
		c.cdepth0++
		c.cdepth = max(c.cdepth, c.cdepth0)
		loop := c.inst(InstCntLoop)
		g := c.emit(body)
		inc := c.inst(InstCntInc)
		c.cdepth0--
		c.patch(g.outs, inc)
		for _, pc := range []int32{init, loop, inc} {
			i := &c.insts[pc]
			i.Slot, i.Min, i.Max, i.Lazy, i.Out = uint8(slot), int32(n.Min), int32(n.Max), n.Lazy, loop
		}
		c.insts[inc].Free = c.counters[n]
		c.insts[loop].Out = g.start
		return frag{init, c.one(arg(loop))}
	}
	// Kopie: Min ciał obowiązkowych, potem pętla albo łańcuch ciał opcjonalnych.
	var f frag
	started := false
	add := func(g frag) {
		if started {
			c.patch(f.outs, g.start)
		} else {
			f.start, started = g.start, true
		}
		f.outs = g.outs
	}
	required := n.Min
	if n.Max == syntax.Unbounded {
		required--
	}
	for range required {
		add(c.emit(body))
	}
	if n.Max == syntax.Unbounded {
		add(c.emitPlus(n))
		return f
	}
	exits := none()
	for range n.Max - n.Min {
		sp, toBody, exit := c.split(n.Lazy)
		g := c.emit(body)
		*c.field(toBody) = g.start
		add(frag{sp, g.outs})
		exits = c.join(exits, c.one(exit))
	}
	f.outs = c.join(f.outs, exits)
	return f
}

// emitPlus wydaje ciało i rozgałęzienie z powrotem do niego: jedno albo więcej powtórzeń bez kopii.
func (c *compiler) emitPlus(n *syntax.Node) frag {
	g := c.emit(n.Sub[0])
	sp, toBody, exit := c.split(n.Lazy)
	c.patch(g.outs, sp)
	*c.field(toBody) = g.start
	return frag{g.start, c.one(exit)}
}
