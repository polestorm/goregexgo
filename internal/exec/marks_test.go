package exec

import (
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// FindAll z mapą początków (ADR 0010) daje te same dopasowania i pozycje grup co bez niej, także z kotwicami
// i na napisach z #xA, a liczba kroków nie zależy od tego, co maszyna liczyła wcześniej. Mapa zgadza się
// z próbą dopasowania od każdej pozycji z osobna.
// REQ: CORE-017, DET-004
func TestMarksAgree(t *testing.T) {
	seed, n := int64(20261216), 60000
	if v, err := strconv.ParseInt(os.Getenv("GOREGEXGO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if v, err := strconv.Atoi(os.Getenv("GOREGEXGO_CASES")); err == nil {
		n = v
	}
	if testing.Short() {
		n /= 10
	}
	g := &generator{rnd: rand.New(rand.NewSource(seed))}
	used, anchored, matched := 0, 0, 0
	anchor := func(ops ...syntax.Op) *syntax.Node { return &syntax.Node{Op: ops[g.rnd.Intn(len(ops))]} }
	for i := range n {
		g.groups = 0
		tree := g.node(4)
		if i%3 == 0 {
			tree = cat(anchor(syntax.OpBeginText, syntax.OpBeginLine, syntax.OpEndLine, syntax.OpEmpty), tree,
				anchor(syntax.OpEndText, syntax.OpEndLine, syntax.OpBeginLine, syntax.OpEmpty))
		}
		p, err := prog.Compile(tree, prog.Options{})
		if err != nil {
			continue
		}
		marked, plain := New(p, Limits{}), New(p, Limits{})
		plain.noBack = true
		for range 4 {
			input := g.input() + g.input() + g.input()
			marks := marked.startMarks(input)
			if marks == nil {
				break
			}
			if i < 2000 { // mapa wprost: od każdej pozycji próba zakotwiczona tylko tam
				for pos := 0; pos <= len(input); pos++ {
					if pos < len(input) && !utf8.RuneStart(input[pos]) {
						continue // FindAll zaczyna tylko na granicy znaku
					}
					plain.anchor = true
					caps, ok, _ := plain.run(input, pos, 0, false)
					plain.anchor = false
					want := ok && caps[0] == pos
					if got := marks[pos>>6]&(1<<(pos&63)) != 0; got != want {
						t.Fatalf("case %d: %s on %q at %d: marked %v, a match starts there %v", i, re2(tree), input, pos, got, want)
					}
				}
			}
			used++
			if strings.ContainsAny(re2(tree), "^$") {
				anchored++
			}
			for _, groups := range []int{0, p.NumGroups} {
				got, e1 := marked.FindAll(input, groups)
				steps := marked.Steps()
				want, e2 := plain.FindAll(input, groups)
				if e1 != nil || e2 != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("case %d: %s on %q: with marks %v (%v), without %v (%v)", i, re2(tree), input, got, e1, want, e2)
				}
				matched += len(got)
				fresh := New(p, Limits{})
				if _, _ = fresh.FindAll(input, groups); fresh.Steps() != steps {
					t.Fatalf("case %d: %s on %q: %d steps, a fresh machine %d", i, re2(tree), input, steps, fresh.Steps())
				}
			}
		}
	}
	if used < n/10 || anchored < n/100 || matched < n/10 {
		t.Errorf("%d inputs with marks (%d with anchors), %d matches: the test did not exercise them", used, anchored, matched)
	}
	t.Logf("%d inputs with marks (%d with anchors), %d matches", used, anchored, matched)
}

// Napis dłuższy niż maxMarked idzie dawnym torem; wynik ten sam.
func TestMarksLongInput(t *testing.T) {
	p := compile(t, cat(syntax.Group(1, plus(set('a', 'z'))), lit("e ")), prog.Options{})
	if p.Single() != nil {
		t.Fatal("the program should be ambiguous")
	}
	m := New(p, Limits{})
	short := strings.Repeat("abe ", 1000)
	if m.startMarks(short) == nil || m.startMarks(strings.Repeat(short, maxMarked/len(short)+1)) != nil {
		t.Fatal("marks for the short input only")
	}
	long := strings.Repeat(short, maxMarked/len(short)+1)
	all, err := m.FindAll(long, 1)
	if err != nil || len(all) != len(long)/4 || all[1][0] != 4 || all[1][3] != 6 {
		t.Fatalf("%d matches, %v", len(all), err)
	}
}

// Przebieg wstecz kosztuje najwyżej (długość napisu + 1) × 2 × koszt programu, także dla wyrażenia,
// w którym na każdej pozycji żyje wiele wątków.
// REQ: SAFE-001
func TestMarksSteps(t *testing.T) {
	trees := []*syntax.Node{
		cat(syntax.Group(1, plus(set('a', 'z'))), lit("e ")),
		cat(star(alt(lit("a"), lit("aa"), syntax.Group(1, plus(lit("a"))))), lit("b")),
		cat(&syntax.Node{Op: syntax.OpBeginLine}, plus(alt(set('a', 'b'), lit("a"))), &syntax.Node{Op: syntax.OpEndLine}),
	}
	for _, tree := range trees {
		p := compile(t, tree, prog.Options{})
		if p.Single() != nil {
			t.Fatalf("%s: a single-thread table", re2(tree))
		}
		m := New(p, Limits{})
		for _, n := range []int{1000, 10000, 100000} {
			input := strings.Repeat("ab\naa", n/5)
			m.budget(input)
			m.steps = 0
			if m.startMarks(input) == nil {
				t.Fatalf("%s: no marks", re2(tree))
			}
			if bound := int64(len(input)+1) * 2 * p.Cost; m.steps > bound {
				t.Errorf("%s, %d bytes: %d steps, the bound is %d", re2(tree), len(input), m.steps, bound)
			}
		}
	}
}

// FindAll jest liniowy także wtedy, gdy mocniejsza gałąź czyta daleko i przegrywa: a.*b|a na „aaa…” bez „b”.
// Bez odcinania każde z n dopasowań czytało resztę napisu, czyli razem około n²/2 znaków.
// REQ: SAFE-012
func TestFindAllLinear(t *testing.T) {
	dot := set(0, '\n'-1, '\n'+1, 0x10FFFF)
	trees := []*syntax.Node{
		alt(cat(lit("a"), star(dot), lit("b")), lit("a")),
		alt(cat(star(alt(lit("a"), lit("ab"))), lit("c")), syntax.Group(1, lit("a"))),
		alt(cat(syntax.Group(1, plus(set('a', 'z'))), star(dot), lit("!")), syntax.Group(2, set('a', 'z'))),
	}
	for _, tree := range trees {
		p := compile(t, tree, prog.Options{})
		m := New(p, Limits{MaxSteps: -1})
		for _, n := range []int{1000, 10000, 100000} {
			input := strings.Repeat("a", n)
			all, err := m.FindAll(input, p.NumGroups)
			if err != nil || len(all) != n {
				t.Fatalf("%s, %d letters: %d matches, %v", re2(tree), n, len(all), err)
			}
			if bound := 3 * int64(n+1) * p.Cost; m.Steps() > bound {
				t.Errorf("%s, %d letters: %d steps, the bound is %d", re2(tree), n, m.Steps(), bound)
			}
			t.Logf("%s, %d letters: %d steps, cost %d", re2(tree), n, m.Steps(), p.Cost)
		}
	}
}
