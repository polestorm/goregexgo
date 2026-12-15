package prog

import (
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/polestorm/goregexgo/internal/charset"
	"github.com/polestorm/goregexgo/internal/syntax"
)

var a = syntax.Char(charset.Of('a'))

func rep(sub *syntax.Node, min, max int) *syntax.Node { return syntax.Repeat(sub, min, max, false) }

func wantCode(t *testing.T, name string, tree *syntax.Node, opts Options, code Code) {
	t.Helper()
	p, err := Compile(tree, opts)
	if err == nil || err.Code != code {
		t.Errorf("%s: got %v, %v; want the error %s", name, p != nil, err, code)
	}
}

// Rozmiar programu nie zależy od wartości licznika, gdy licznik jest duży.
// REQ: CORE-007, SAFE-006
func TestCountersAreNotCopied(t *testing.T) {
	for _, tree := range []*syntax.Node{
		rep(a, syntax.MaxRepeat, syntax.MaxRepeat),
		rep(a, 0, syntax.MaxRepeat),
		rep(a, 100000, syntax.Unbounded),
		rep(rep(rep(rep(a, 5000, 9000), 5000, 9000), 5000, 9000), 5000, 9000),
		// znalezisko KI-15 z goxsdgo: liczniki zagnieżdżone, których kopiowanie zajmowało ponad 10 GB
		rep(rep(rep(syntax.Concat(a, a, a), 1000, 1000), 1000, 1000), 1000, 1000),
	} {
		p, err := Compile(tree, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Insts) > 32 {
			t.Errorf("%d instructions", len(p.Insts))
		}
	}
	// Mały licznik ciała, które nie pasuje do napisu pustego, jest kopiowany: bez instrukcji licznika.
	p, err := Compile(rep(a, 2, 4), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if p.Counters != 0 || len(p.Insts) != 7 {
		t.Errorf("a{2,4}: %d counters, %d instructions", p.Counters, len(p.Insts))
	}
	// Ciało, które pasuje do napisu pustego, zawsze dostaje pętlę z licznikiem.
	if p, _ = Compile(rep(rep(a, 0, 1), 2, 4), Options{}); p.Counters != 1 {
		t.Errorf("(a?){2,4}: %d counters", p.Counters)
	}
}

// REQ: SAFE-005, SAFE-006
func TestLimits(t *testing.T) {
	deep := a
	for range DefaultMaxNesting {
		deep = syntax.Group(1, deep)
	}
	wantCode(t, "nesting", deep, Options{}, CodeTooDeep)
	if _, err := Compile(deep, Options{MaxNesting: -1}); err != nil {
		t.Errorf("nesting without a limit: %v", err)
	}
	wantCode(t, "nesting, own limit", syntax.Concat(syntax.Concat(a)), Options{MaxNesting: 2}, CodeTooDeep)

	var long []*syntax.Node
	for range 100 {
		long = append(long, a)
	}
	wantCode(t, "program size", syntax.Concat(long...), Options{MaxProgram: 100}, CodeTooLarge)
	if _, err := Compile(syntax.Concat(long...), Options{MaxProgram: 101}); err != nil {
		t.Errorf("program of exactly the limit: %v", err)
	}
	// Kopie liczone są przed wydaniem instrukcji: limit rozmiaru działa bez alokacji programu.
	wantCode(t, "copies", rep(rep(rep(a, 30, 30), 30, 30), 30, 30), Options{ExpandLimit: 1 << 30, MaxProgram: 1000}, CodeTooLarge)

	five := a
	for range MaxCounterDepth + 1 {
		five = rep(five, 1000, 2000)
	}
	wantCode(t, "nested counters", five, Options{}, CodeTooLarge)
}

// REQ: CORE-001
func TestInvalidTrees(t *testing.T) {
	// Zmienna, nie stała: na platformie 32-bitowej MaxRepeat+1 nie mieści się w int i jako stała nie
	// skompilowałoby się; tam suma zawija się do liczby ujemnej, którą kompilator też odrzuca.
	maxRepeat := syntax.MaxRepeat
	for name, tree := range map[string]*syntax.Node{
		"nil":                    nil,
		"nil child":              syntax.Concat(a, nil),
		"unsorted set":           syntax.Char(charset.Set{{Lo: 'b', Hi: 'c'}, {Lo: 'a', Hi: 'a'}}),
		"empty alternation":      syntax.Alternate(),
		"group without a number": syntax.Group(0, a),
		"group without a child":  {Op: syntax.OpGroup, Index: 1},
		"negative minimum":       rep(a, -1, 2),
		"maximum below minimum":  rep(a, 3, 2),
		"maximum too large":      rep(a, 0, maxRepeat+1),
		"repeat of two":          {Op: syntax.OpRepeat, Sub: []*syntax.Node{a, a}},
		"unknown kind":           {Op: 99},
	} {
		wantCode(t, name, tree, Options{}, CodeInvalidTree)
	}
	wantCode(t, "back-reference to a missing group", &syntax.Node{Op: syntax.OpBackref, Index: 1}, Options{}, CodeInvalidTree)
	wantCode(t, "back-reference without a number", syntax.Concat(syntax.Group(1, a), &syntax.Node{Op: syntax.OpBackref}), Options{}, CodeInvalidTree)
}

// Program dla toru z nawrotami: powstaje dla drzewa z odwołaniem i na życzenie; pętla o ciele, które pasuje
// do napisu pustego, jest w nim pętlą z licznikiem, a zagnieżdżenie takich pętli nie ma granicy czterech.
// REQ: CORE-009
func TestBacktrackProgram(t *testing.T) {
	ref := &syntax.Node{Op: syntax.OpBackref, Index: 1, Fold: true}
	p, err := Compile(syntax.Concat(syntax.Group(1, a), ref), Options{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, inst := range p.Insts {
		if inst.Op == InstBackref && inst.Arg == 1 && inst.Fold {
			found = true
		}
	}
	if !p.Backtrack || !found {
		t.Errorf("program of a back-reference: Backtrack %v, instruction found %v", p.Backtrack, found)
	}
	star := func(n *syntax.Node) *syntax.Node { return syntax.Repeat(n, 0, syntax.Unbounded, false) }
	nested := star(star(star(star(star(star(a))))))
	plain, err := Compile(nested, Options{})
	if err != nil || plain.Backtrack || plain.Counters != 5 {
		t.Errorf("plain program: Backtrack %v, counters %d, %v", plain.Backtrack, plain.Counters, err)
	}
	forced, err := Compile(nested, Options{Backtrack: true})
	if err != nil || !forced.Backtrack || forced.Counters != 5 || len(forced.Insts) != len(plain.Insts) {
		t.Errorf("forced program: counters %d, %v", forced.Counters, err)
	}
	// Tor bez nawrotów trzyma liczniki w stanie wątku, więc ma granicę zagnieżdżenia; tor z nawrotami nie.
	deep := a
	for range MaxCounterDepth + 2 {
		deep = star(deep)
	}
	wantCode(t, "nested empty loops", deep, Options{}, CodeTooLarge)
	if _, err := Compile(deep, Options{Backtrack: true}); err != nil {
		t.Errorf("nested empty loops for the backtracking track: %v", err)
	}
	if simple, _ := Compile(star(a), Options{Backtrack: true}); simple.Counters != 0 {
		t.Errorf("a loop that always consumes got a counter")
	}
}

func TestProgramFacts(t *testing.T) {
	tree := syntax.Concat(syntax.Group(1, rep(a, 3, 5)), syntax.Alternate(a, syntax.Group(2, syntax.Concat(a, a))), rep(syntax.Group(3, a), 0, 0))
	p, err := Compile(tree, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if p.NumGroups != 3 || p.MinLen != 4 {
		t.Errorf("groups %d, minimal length %d", p.NumGroups, p.MinLen)
	}
	if huge, _ := Compile(rep(rep(a, syntax.MaxRepeat, syntax.MaxRepeat), syntax.MaxRepeat, syntax.MaxRepeat), Options{}); huge.MinLen != int64(syntax.MaxRepeat)*syntax.MaxRepeat || huge.Cost < huge.MinLen {
		t.Errorf("minimal length %d, cost %d", huge.MinLen, huge.Cost)
	}
	sat := a
	for range 4 {
		sat = rep(sat, syntax.MaxRepeat, syntax.MaxRepeat)
	}
	if p, _ := Compile(sat, Options{}); p.MinLen != saturated || p.Cost != saturated {
		t.Errorf("saturation: minimal length %d, cost %d", p.MinLen, p.Cost)
	}
	// Kompilacja nie zmienia drzewa i jest powtarzalna.
	p2, _ := Compile(tree, Options{})
	if len(p.Insts) != len(p2.Insts) {
		t.Error("two compilations differ")
	}
	for i := range p.Insts {
		x, y := p.Insts[i], p2.Insts[i]
		if x.Op != y.Op || x.Out != y.Out || x.Arg != y.Arg || x.Min != y.Min || x.Max != y.Max || x.Depth != y.Depth {
			t.Errorf("instruction %d differs", i)
		}
	}
}

// Napisy wymagane: sąsiednie znaki konkatenacji łączą się w jeden napis, alternatywa zostawia to, co wspólne
// (cały napis albo pojedyncze znaki), licznik od zera nie wymaga niczego.
// REQ: CORE-015
func TestRequired(t *testing.T) {
	c := func(r rune) *syntax.Node { return syntax.Char(charset.Of(r)) }
	word := func(s string) *syntax.Node {
		var sub []*syntax.Node
		for _, r := range s {
			sub = append(sub, c(r))
		}
		return syntax.Concat(sub...)
	}
	b, x, dash := c('b'), c('X'), c('-')
	ab := syntax.Char(charset.Set{{Lo: 'a', Hi: 'b'}})
	lower := syntax.Char(charset.Set{{Lo: 'a', Hi: 'z'}})
	any := syntax.Char(charset.Set{{Lo: 0, Hi: 0x10FFFF}})
	plus := func(n *syntax.Node) *syntax.Node { return rep(n, 1, syntax.Unbounded) }
	star := func(n *syntax.Node) *syntax.Node { return rep(n, 0, syntax.Unbounded) }
	for _, tt := range []struct {
		tree *syntax.Node
		want string
	}{
		{a, "a"},
		{ab, ""},
		{syntax.Concat(star(star(a)), b), "b"},
		{syntax.Concat(a, dash, x), "a-X"},
		{syntax.Alternate(syntax.Concat(a, b), syntax.Concat(b, x)), "b"},
		{syntax.Alternate(syntax.Concat(a, b), syntax.Concat(a, b)), "ab"},
		{syntax.Alternate(syntax.Concat(word("ab"), lower, word("cd")), syntax.Concat(word("cd"), lower, word("xb"))), "cd b"},
		{syntax.Alternate(a, b), ""},
		{syntax.Alternate(a, &syntax.Node{Op: syntax.OpEmpty}), ""},
		{rep(syntax.Group(1, syntax.Concat(a, b)), 2, 5), "ab"},
		{rep(syntax.Concat(a, b), 2, 2), "abab"},
		{rep(a, 0, 5), ""},
		{rep(a, 0, 0), ""},
		{syntax.Concat(&syntax.Node{Op: syntax.OpBeginLine}, a, &syntax.Node{Op: syntax.OpEndText}), "a"},
		{syntax.Concat(syntax.Group(1, a), &syntax.Node{Op: syntax.OpBackref, Index: 1}, b), "a b"},
		// Wyrażenia z pomiaru: adres i napis po dowolnych znakach.
		{syntax.Concat(plus(lower), c('@'), plus(lower), word(".org")), ".org @"},
		{syntax.Concat(word("total"), star(any), word("zzz")), "total zzz"},
		// Grupa w środku ciągu znaków go nie przerywa.
		{syntax.Concat(a, syntax.Group(1, word("-X")), b), "a-Xb"},
		// Najwyżej trzy, najpierw te z najrzadszym znakiem, przy równych dłuższe: znak spoza ASCII,
		// interpunkcja, wielka litera przed małymi literami.
		{syntax.Concat(word("ab"), lower, word("cd"), lower, x, lower, dash, lower, c('é')), "é - X"},
		{syntax.Concat(word("ab"), lower, word("cde"), lower, word("fg"), lower, word("hij")), "cde hij ab"},
		// Napis dłuższy niż 64 bajty jest dzielony; część zawarta w innej nic nie dodaje.
		{word(strings.Repeat("ab", 40)), strings.Repeat("ab", 32)},
		{word(strings.Repeat("ab", 32) + "xyz"), strings.Repeat("ab", 32) + " xyz"},
	} {
		p, err := Compile(tt.tree, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(p.Required, " "); got != tt.want {
			t.Errorf("required strings: got %q, want %q", got, tt.want)
		}
	}
}

// Oba sposoby liczenia klas dają ten sam podział, a maska ASCII zbioru zgadza się ze zbiorem.
// REQ: CORE-014
func TestClassesAgree(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	for range 2000 {
		var sets []*CharSet
		points := []rune{0, 128}
		lines := rnd.Intn(2) == 0
		if lines {
			points = append(points, '\n', '\n'+1)
		}
		for range 1 + rnd.Intn(60) {
			var set charset.Set
			for range rnd.Intn(5) {
				lo := rune(rnd.Intn(300))
				set = append(set, charset.Range{Lo: lo, Hi: lo + rune(rnd.Intn(40))})
			}
			set = set.Normalize()
			cs := newCharSet(set)
			for ch := rune(0); ch < 128; ch++ {
				if got := cs.ASCII[ch>>6]&(1<<(uint(ch)&63)) != 0; got != set.Contains(ch) {
					t.Fatalf("%v: ASCII mask says %v for %U", set, got, ch)
				}
			}
			sets = append(sets, &cs)
			for _, r := range set {
				points = append(points, r.Lo, r.Hi+1)
			}
		}
		slices.Sort(points)
		points = slices.Compact(points)
		var a, b Classes
		ca, cb := a.bySignature(points, sets, lines), b.byRefinement(points, sets, lines)
		if !slices.Equal(ca, cb) || a.N != b.N || !reflect.DeepEqual(a.member, b.member) {
			t.Fatalf("signature: %d classes %v, refinement: %d classes %v", a.N, ca, b.N, cb)
		}
	}
}
