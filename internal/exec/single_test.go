package exec

import (
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/goregexgo/internal/charset"
	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Które programy mają tablicę programu jednoznacznego.
// REQ: CORE-017
func TestSingleTable(t *testing.T) {
	a, b, lower, digit := lit("a"), lit("b"), set('a', 'z'), set('0', '9')
	for _, tt := range []struct {
		name string
		tree *syntax.Node
		want bool
	}{
		{"[a-z]+", plus(lower), true},
		{"([0-9]{4})-([0-9]{2})", cat(group(1, rep(digit, 4, 4)), lit("-"), group(2, rep(digit, 2, 2))), true},
		{"(a|b)+", plus(group(1, alt(a, b))), true},
		{"[a-z]+?", lazy(lower, 1, syntax.Unbounded), true},
		{"[a-z]+?a: pętla i wyjście na ten sam znak", cat(lazy(lower, 1, syntax.Unbounded), a), false},
		{"a|ab", alt(a, lit("ab")), false},
		{"a*: pasuje do napisu pustego", star(a), false},
		{"^a", cat(&syntax.Node{Op: syntax.OpBeginText}, a), true},
		{"^([a-z]+)$ z flagą m", cat(&syntax.Node{Op: syntax.OpBeginLine}, group(1, plus(lower)), &syntax.Node{Op: syntax.OpEndLine}), true},
		{"a(?:$|b)", cat(a, alt(&syntax.Node{Op: syntax.OpEndText}, b)), true},
		{"^$: pasuje do napisu pustego", cat(&syntax.Node{Op: syntax.OpBeginText}, &syntax.Node{Op: syntax.OpEndText}), false},
	} {
		p := compile(t, tt.tree, prog.Options{})
		if got := p.Single() != nil; got != tt.want {
			t.Errorf("%s: table %v, want %v", tt.name, got, tt.want)
		}
	}
}

// Tablica programu jednoznacznego daje te same dopasowania i pozycje grup co listy wątków, także na długich
// napisach i od środka napisu, a liczba kroków nie zależy od tego, co maszyna liczyła wcześniej.
// REQ: CORE-017, DET-004
func TestSingleAgrees(t *testing.T) {
	seed, n := int64(20261215), 60000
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
	used, matched, anchored, anchoredMatched := 0, 0, 0, 0
	anchor := func(ops ...syntax.Op) *syntax.Node { return &syntax.Node{Op: ops[g.rnd.Intn(len(ops))]} }
	for i := range n {
		g.groups = 0
		tree := g.node(4)
		if i%3 == 0 { // kotwice na brzegach, gdzie w losowym drzewie trafiają rzadko
			tree = cat(anchor(syntax.OpBeginText, syntax.OpBeginLine, syntax.OpBeginLine, syntax.OpEmpty), tree,
				anchor(syntax.OpEndText, syntax.OpEndLine, syntax.OpEndLine, syntax.OpEmpty))
		}
		p, err := prog.Compile(tree, prog.Options{})
		if err != nil || p.Single() == nil {
			continue
		}
		used++
		if p.Single().Anchored {
			anchored++
		}
		single, lists := New(p, Limits{}), New(p, Limits{})
		lists.noSingle = true
		for range 4 {
			input := g.input() + g.input() + g.input()
			for _, groups := range []int{0, p.NumGroups} {
				got, e1 := single.FindAll(input, groups)
				steps := single.Steps()
				want, e2 := lists.FindAll(input, groups)
				if e1 != nil || e2 != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("case %d: %s on %q: single %v (%v), lists %v (%v)", i, re2(tree), input, got, e1, want, e2)
				}
				matched += len(got)
				if p.Single().Anchored {
					anchoredMatched += len(got)
				}
				fresh := New(p, Limits{})
				if _, _ = fresh.FindAll(input, groups); fresh.Steps() != steps {
					t.Fatalf("case %d: %s on %q: %d steps, a fresh machine %d", i, re2(tree), input, steps, fresh.Steps())
				}
			}
			from := min(len(input), 3)
			a, ok1, _ := single.Search(input, from, p.NumGroups)
			b, ok2, _ := lists.Search(input, from, p.NumGroups)
			if ok1 != ok2 || (ok1 && !same(a, b)) {
				t.Fatalf("case %d: %s on %q from %d: single %v, lists %v", i, re2(tree), input, from, a, b)
			}
		}
	}
	if used < n/100 || anchored < n/100 || matched < n/10 || anchoredMatched < n/100 {
		t.Errorf("%d programs of %d with a table (%d with anchors), %d matches (%d): the test did not exercise them", used, n, anchored, matched, anchoredMatched)
	}
	t.Logf("%d programs of %d with a table (%d with anchors), %d matches (%d)", used, n, anchored, matched, anchoredMatched)
}

// Nieudane próby nie psują liniowości: [a-z]+@ w długim ciągu liter z @ przed nim, od każdej litery próba do
// końca ciągu. Po przekroczeniu limitu pracy resztę przejmują listy wątków. Budżet kroków działa w obu.
// REQ: CORE-017, SAFE-001, SAFE-009
func TestSingleLinear(t *testing.T) {
	p := compile(t, cat(plus(set('a', 'z')), lit("@")), prog.Options{})
	if p.Single() == nil {
		t.Fatal("no table")
	}
	m := New(p, Limits{})
	for _, n := range []int{1000, 10000, 100000} {
		input := strings.Repeat("a", n) + " @"
		all, err := m.FindAll(input, 0)
		if len(all) != 0 || err != nil {
			t.Fatalf("%d: %v, %v", n, all, err)
		}
		if bound := int64(len(input)+1) * (p.Cost + failedPerByte + 1); m.Steps() > bound+failedBase {
			t.Errorf("%d letters: %d steps, the bound is %d", n, m.Steps(), bound)
		}
		// Dopasowanie za długim ciągiem: ta sama pozycja, choć znalazł ją drugi tor.
		caps, ok, err := m.Search(input+" x@", 0, 0)
		if !ok || err != nil || caps[0] != len(input)+1 {
			t.Errorf("%d: %v, %v, %v", n, caps, ok, err)
		}
	}
	m.SetMaxSteps(500)
	if _, err := m.FindAll(strings.Repeat("a", 100000)+"@", 0); err == nil || err.Code != CodeBudget || m.Steps() != 501 {
		t.Errorf("budget of 500: %v, %d steps", err, m.Steps())
	}
}

// Zapis pozycji po tymczasowym dopasowaniu: dłuższa próba zmienia grupę i się nie udaje, więc zostają pozycje
// z ostatniego dopasowania.
// REQ: CORE-017, CORE-004
func TestSingleKeepsMatch(t *testing.T) {
	// (a)(?:-(a))*(?:-(b)c)? ma wybór po "-", więc osobne znaki: (a)(?:-(a))*(?:\+(b)c)?
	tree := cat(group(1, lit("a")), star(cat(lit("-"), group(2, lit("a")))), opt(cat(lit("+"), group(3, lit("b")), lit("c"))))
	p := compile(t, tree, prog.Options{})
	if p.Single() == nil {
		t.Fatal("no table")
	}
	m := New(p, Limits{})
	for input, want := range map[string][]int{
		"a-a-a+b":  {0, 5, 0, 1, 4, 5, -1, -1},
		"a-a+bc":   {0, 6, 0, 1, 2, 3, 4, 5},
		"a-":       {0, 1, 0, 1, -1, -1, -1, -1},
		"ż-a-a-ż+": {3, 6, 3, 4, 5, 6, -1, -1},
	} {
		if got, ok, err := m.Search(input, 0, 3); !ok || err != nil || !same(got, want) {
			t.Errorf("%q: %v, %v, %v, want %v", input, got, ok, err, want)
		}
	}
}

// Kotwice w tablicy: wiersze z pozycjami grup, #xA na końcu napisu (po nim nie ma wiersza) i dopasowanie,
// które zależy od następnego znaku.
// REQ: CORE-017, CORE-005
func TestSingleAnchors(t *testing.T) {
	begin, end := &syntax.Node{Op: syntax.OpBeginLine}, &syntax.Node{Op: syntax.OpEndLine}
	notNL := syntax.Char(charset.Of('\n').Invert())
	for _, tt := range []struct {
		name  string
		tree  *syntax.Node
		input string
		want  [][]int
	}{
		{"^(.+)$", cat(begin, group(1, plus(notNL)), end), "ab\n\nżc\n", [][]int{{0, 2, 0, 2}, {4, 7, 4, 7}}},
		{"(a)(?:$|b)", cat(group(1, lit("a")), alt(end, lit("b"))), "abaca\naa", [][]int{{0, 2, 0, 1}, {4, 5, 4, 5}, {7, 8, 7, 8}}},
		{`a\n^b`, cat(lit("a\n"), begin, lit("b")), "a\nba\n", [][]int{{0, 3}}},
		{`a\n(?:^|b)`, cat(lit("a\n"), alt(begin, lit("b"))), "a\nca\n", [][]int{{0, 2}}},
		{"^a bez flagi m", cat(&syntax.Node{Op: syntax.OpBeginText}, lit("a")), "aa\na", [][]int{{0, 1}}},
		{"a$ bez flagi m", cat(lit("a"), &syntax.Node{Op: syntax.OpEndText}), "a\naa", [][]int{{3, 4}}},
	} {
		p := compile(t, tt.tree, prog.Options{})
		if p.Single() == nil || !p.Single().Anchored {
			t.Errorf("%s: no table with anchors", tt.name)
			continue
		}
		if got, err := New(p, Limits{}).FindAll(tt.input, p.NumGroups); err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s on %q: %v, %v, want %v", tt.name, tt.input, got, err, tt.want)
		}
	}
}
