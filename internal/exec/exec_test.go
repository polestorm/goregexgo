package exec

import (
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

func compile(t testing.TB, n *syntax.Node, opts prog.Options) *prog.Prog {
	t.Helper()
	p, err := prog.Compile(n, opts)
	if err != nil {
		t.Fatalf("compile %s: %v", re2(n), err)
	}
	return p
}

// Dwa sposoby kompilacji liczników: zawsze pętla z licznikiem albo kopie, gdzie tylko wolno.
var (
	counters = prog.Options{ExpandLimit: -1}
	copies   = prog.Options{ExpandLimit: 1 << 16}
)

// REQ: CORE-002, CORE-004, CORE-008
func TestSearch(t *testing.T) {
	tests := []struct {
		name  string
		tree  *syntax.Node
		input string
		want  []int // nil: brak dopasowania
	}{
		{"literal", lit("bra"), "abracadabra", []int{1, 4}},
		{"no match", lit("x"), "abracadabra", nil},
		{"first alternative wins", alt(group(1, lit("ab")), group(2, lit("a"))), "abcd", []int{0, 2, 0, 2, -1, -1}},
		{"first alternative wins even when shorter", alt(lit("a"), lit("ab")), "ab", []int{0, 1}},
		{"greedy", cat(lit("a"), star(any), lit("a")), "abracadabra", []int{0, 11}},
		{"lazy", cat(lit("a"), lazy(any, 0, syntax.Unbounded), lit("a")), "abracadabra", []int{0, 4}},
		{"lazy plus", lazy(lit("A"), 1, syntax.Unbounded), "AAAA", []int{0, 1}},
		{"last iteration of a group", plus(group(1, set('a', 'c'))), "abc", []int{0, 3, 2, 3}},
		{"group that did not take part", cat(opt(group(1, lit("x"))), lit("a")), "a", []int{0, 1, -1, -1}},
		{"empty pattern", empty, "abc", []int{0, 0}},
		{"empty set matches nothing", set(), "abc", nil},
		{"begin of text", cat(bot, lit("bra")), "abracadabra", nil},
		{"end of text", cat(lit("bra"), eot), "abracadabra", []int{8, 11}},
		{"end of line before a newline", cat(lit("a"), eol), "ba\nca", []int{1, 2}},
		{"begin of line after a newline", cat(bol, lit("c")), "ba\nca", []int{3, 4}},
		// F&O 5.6.2: ^ nie pasuje po znaku nowego wiersza, który kończy napis; $ pasuje przed nim i na końcu.
		{"no begin of line after the final newline", cat(lit("\n"), bol), "a\n", nil},
		{"begin of line after a newline that is not final", cat(lit("\n"), bol), "a\nb", []int{1, 2}},
		{"end of line at the end after a newline", cat(lit("\n"), eol), "a\n", []int{1, 2}},
		{"exact counter", rep(lit("a"), 3, 3), "aaaa", []int{0, 3}},
		{"counter range, greedy", rep(lit("a"), 2, 3), "aaaa", []int{0, 3}},
		{"counter range, lazy", lazy(lit("a"), 2, 3), "aaaa", []int{0, 2}},
		{"counter not reached", rep(lit("a"), 5, 7), "aaaa", nil},
		{"open counter", rep(lit("a"), 2, syntax.Unbounded), "baaaa", []int{1, 5}},
		{"counter of a group", rep(group(1, set('a', 'c')), 2, 3), "abcab", []int{0, 3, 2, 3}},
		{"nested counters", rep(cat(rep(lit("a"), 2, 2), lit("b")), 2, 2), "aabaabaab", []int{0, 6}},
		{"zero counter", cat(lit("a"), rep(group(1, lit("b")), 0, 0), lit("c")), "abc ac", []int{4, 6, -1, -1}},
		{"multi-byte characters", cat(lit("é"), group(1, plus(any))), "zé😀", []int{1, 7, 3, 7}},
	}
	for _, tt := range tests {
		for mode, opts := range map[string]prog.Options{"default": {}, "counters": counters, "copies": copies} {
			p := compile(t, tt.tree, opts)
			got, ok, err := New(p, Limits{}).Search(tt.input, 0, p.NumGroups)
			if err != nil {
				t.Errorf("%s (%s): %v", tt.name, mode, err)
				continue
			}
			if !ok {
				got = nil
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("%s (%s): %s on %q: got %v, want %v", tt.name, mode, re2(tt.tree), tt.input, got, tt.want)
			}
			// Sama odpowiedź „pasuje” nie zależy od tego, czy wywołujący chce pozycji.
			if _, yes, _ := New(p, Limits{}).Search(tt.input, 0, -1); yes != (tt.want != nil) {
				t.Errorf("%s (%s): match without positions: %v", tt.name, mode, yes)
			}
		}
	}
}

// REQ: CORE-006
func TestFull(t *testing.T) {
	tests := []struct {
		tree  *syntax.Node
		input string
		want  []int
	}{
		{lit("abc"), "abc", []int{0, 3}},
		{lit("abc"), "abcd", nil},
		{lit("abc"), "zabc", nil},
		// Krótsza alternatywa ma pierwszeństwo, ale nie daje całego napisu: wygrywa następna.
		{alt(group(1, lit("a")), group(2, lit("ab"))), "ab", []int{0, 2, -1, -1, 0, 2}},
		{cat(lazy(any, 0, syntax.Unbounded), group(1, star(lit("b")))), "abb", []int{0, 3, 1, 3}},
		{star(lit("a")), "", []int{0, 0}},
		{rep(set('0', '9'), 2, 4), "12345", nil},
		{rep(set('0', '9'), 2, 4), "1234", []int{0, 4}},
	}
	for _, tt := range tests {
		for mode, opts := range map[string]prog.Options{"default": {}, "counters": counters, "copies": copies} {
			p := compile(t, tt.tree, opts)
			got, ok, err := New(p, Limits{}).Full(tt.input, p.NumGroups)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				got = nil
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("(%s) %s on %q: got %v, want %v", mode, re2(tt.tree), tt.input, got, tt.want)
			}
		}
	}
}

// Liczniki, których pakiet regexp nie przyjmuje (powyżej 1000), i takie, których kopiowanie zajęłoby pamięć
// proporcjonalną do licznika.
// REQ: CORE-007
func TestLargeCounters(t *testing.T) {
	huge := rep(lit("a"), syntax.MaxRepeat, syntax.MaxRepeat)
	p := compile(t, huge, prog.Options{})
	if len(p.Insts) > 8 {
		t.Errorf("a{2147483647} compiled to %d instructions", len(p.Insts))
	}
	if _, ok, err := New(p, Limits{}).Search("aaa", 0, -1); ok || err != nil {
		t.Errorf("a{2147483647} on aaa: %v, %v", ok, err)
	}
	nested := rep(rep(rep(lit("a"), 1000, 1000), 1000, 1000), 1000, 1000)
	if p := compile(t, nested, prog.Options{}); len(p.Insts) > prog.DefaultExpandLimit+16 || p.Cost < 1_000_000_000 {
		t.Errorf("nested counters: %d instructions, cost %d", len(p.Insts), p.Cost)
	}
	input := strings.Repeat("a", 5000)
	for _, tt := range []struct {
		tree *syntax.Node
		want []int
	}{
		{rep(lit("a"), 5000, 5000), []int{0, 5000}},
		{rep(lit("a"), 5001, 5001), nil},
		{rep(lit("a"), 1200, 3000), []int{0, 3000}},
		{lazy(lit("a"), 1200, 3000), []int{0, 1200}},
		{cat(rep(lit("a"), 1200, syntax.Unbounded), eot), []int{0, 5000}},
		{rep(rep(lit("a"), 50, 50), 100, 100), []int{0, 5000}},
		{cat(rep(rep(lit("a"), 50, 50), 100, 101), eot), []int{0, 5000}},
		{cat(bot, rep(rep(lit("a"), 50, 50), 101, 101)), nil},
	} {
		p := compile(t, tt.tree, prog.Options{})
		got, ok, err := New(p, Limits{}).Search(input, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			got = nil
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %v, want %v", re2(tt.tree), got, tt.want)
		}
	}
}

// Pętle, których ciało pasuje do napisu pustego, kończą się i dają dopasowanie.
// REQ: CORE-013
func TestEmptyIterations(t *testing.T) {
	for _, tt := range []struct {
		tree  *syntax.Node
		input string
		want  []int
	}{
		{star(group(1, star(lit("a")))), "b", []int{0, 0, -1, -1}},
		{plus(group(1, star(lit("a")))), "b", []int{0, 0, 0, 0}},
		{plus(group(1, star(lit("a")))), "aab", []int{0, 2, 0, 2}},
		{rep(group(1, star(lit("a"))), 3, 5), "b", []int{0, 0, 0, 0}},
		// Drugie powtórzenie jest obowiązkowe i puste; przy {1,5} jest nieobowiązkowe, więc go nie ma.
		{rep(group(1, star(lit("a"))), 1000000, 2000000), "aab", []int{0, 2, 2, 2}},
		{rep(group(1, star(lit("a"))), 1, 5), "aab", []int{0, 2, 0, 2}},
		{rep(group(1, star(lit("a"))), 1, syntax.Unbounded), "aab", []int{0, 2, 0, 2}},
		{rep(star(lit("a")), syntax.MaxRepeat, syntax.MaxRepeat), "", []int{0, 0}},
		{cat(rep(opt(lit("a")), 3, 3), eot), "aa", []int{0, 2}},
		{cat(bot, rep(opt(lit("a")), 3, 3), eot), "aaaa", nil},
		// Ciało puste tylko na początku napisu: powtórzenia puste i niepuste liczą się osobno.
		{cat(rep(alt(bot, lit("c")), 2, 2), eot), "c", []int{0, 1}},
		{cat(rep(alt(bot, lit("c")), 3, 3), eot), "cc", []int{0, 2}},
		{cat(rep(alt(bot, lit("c")), 3, 3), eot), "ccc", []int{0, 3}},
		{cat(bot, rep(alt(bot, lit("c")), 3, 3), eot), "cccc", nil},
	} {
		p := compile(t, tt.tree, prog.Options{})
		got, ok, err := New(p, Limits{}).Search(tt.input, 0, p.NumGroups)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			got = nil
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s on %q: got %v, want %v", re2(tt.tree), tt.input, got, tt.want)
		}
	}
}

// REQ: CORE-005
func TestFindAll(t *testing.T) {
	for _, tt := range []struct {
		tree  *syntax.Node
		input string
	}{
		{alt(group(1, lit("ab")), group(2, lit("a"))), "abracadabra"},
		{star(lit("a")), "baaac"},
		{star(lit("a")), ""},
		{lazy(lit("a"), 0, syntax.Unbounded), "aa"},
		{empty, "aé😀"},
		{cat(bol, opt(lit("a"))), "a\naa\n\nb"},
		{eol, "a\n\nb"},
	} {
		p := compile(t, tt.tree, prog.Options{})
		got, err := New(p, Limits{}).FindAll(tt.input, p.NumGroups)
		if err != nil {
			t.Fatal(err)
		}
		want := regexp.MustCompile(re2(tt.tree)).FindAllStringSubmatchIndex(tt.input, -1)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s on %q: got %v, regexp gives %v", re2(tt.tree), tt.input, got, want)
		}
	}
}

// REQ: SAFE-009
func TestStateLimit(t *testing.T) {
	// (a|aa){2000} po n znakach ma wątki z licznikami od n/2 do n; poniżej 2000 to różne stany.
	tree := cat(rep(alt(lit("a"), lit("aa")), 2000, 2000), lit("b"))
	p := compile(t, tree, prog.Options{})
	input := "b" + strings.Repeat("a", 3000) // b na początku: inaczej odpowiada brak znaku wymaganego
	_, _, err := New(p, Limits{MaxStates: 500}).Search(input, 0, -1)
	if err == nil || err.Code != CodeBudget {
		t.Errorf("thread limit: %v", err)
	}
	if _, ok, err := New(p, Limits{MaxStates: 1 << 18}).Search(input+"b", 0, -1); !ok || err != nil {
		t.Errorf("higher limit: %v, %v", ok, err)
	}
	_, _, err = New(p, Limits{MaxSteps: 1000}).Search(input, 0, -1)
	if err == nil || err.Code != CodeBudget {
		t.Errorf("step budget: %v", err)
	}
	// Puste powtórzenia liczone po jednym na jednej pozycji kończą się na limicie stanów, nie zawieszeniem.
	chain := compile(t, rep(alt(bot, lit("c")), syntax.MaxRepeat, syntax.MaxRepeat), prog.Options{})
	if _, _, err = New(chain, Limits{}).Search("c", 0, -1); err == nil || err.Code != CodeBudget {
		t.Errorf("chain of empty iterations: %v", err)
	}
}

// same mówi, czy dwa wyniki dopasowania są równe; nil to brak dopasowania.
func same(a, b []int) bool { return reflect.DeepEqual(a, b) }

// check porównuje nasz wynik z pakietem regexp i oba sposoby kompilacji liczników ze sobą. Zwraca opis
// pierwszej różnicy albo napis pusty.
func check(tree *syntax.Node, input string) string {
	// Jedno drzewo to kilkadziesiąt wywołań, a fuzzer uznaje za zawieszone wejście, które liczy się ponad 10 s.
	// Zagnieżdżone liczniki potrafią dać ponad milion kroków na wywołanie, więc droższe drzewa pomijamy,
	// a wywołania na potrojonym napisie mają budżet (wyniku z błędem budżetu nie porównujemy).
	const maxSteps = 1 << 17
	var tr traits
	tr.scan(tree)
	if tr.beginLine && strings.HasSuffix(input, "\n") {
		return ""
	}
	pattern := re2(tree)
	type result struct {
		search, full []int
		all          [][]int
	}
	overBudget := false
	run := func(opts prog.Options) (result, string) {
		p, cerr := prog.Compile(tree, opts)
		if cerr != nil {
			return result{}, "compile: " + cerr.Error()
		}
		m := New(p, Limits{})
		var r result
		var ok bool
		var err *Error
		// Kontrakt: limit stanów może zadziałać tylko dla programu, którego koszt go przekracza.
		budget := func(err *Error) (result, string) {
			if err.Code == CodeBudget && p.Cost > DefaultMaxStates {
				overBudget = true
				return r, ""
			}
			return r, err.Error()
		}
		if r.search, ok, err = m.Search(input, 0, p.NumGroups); err != nil {
			return budget(err)
		} else if !ok {
			r.search = nil
		}
		if m.Steps() > maxSteps {
			overBudget = true
			return r, ""
		}
		if r.full, ok, err = m.Full(input, p.NumGroups); err != nil {
			return budget(err)
		} else if !ok {
			r.full = nil
		}
		if r.all, err = m.FindAll(input, p.NumGroups); err != nil {
			return budget(err)
		}
		// To samo torem z listami wątków od każdej pozycji, także wtedy, gdy program jest jednoznaczny i ma
		// własną tablicę albo FindAll szuka od mapy początków (ADR 0010).
		lists := New(p, Limits{})
		lists.noSingle, lists.noBack = true, true
		m.SetMaxSteps(maxSteps)
		lists.SetMaxSteps(maxSteps)
		for _, in := range []string{input, input + input + input} {
			for _, groups := range []int{0, p.NumGroups} {
				got, e1 := m.FindAll(in, groups)
				want, e2 := lists.FindAll(in, groups)
				if e1 == nil && e2 == nil && !reflect.DeepEqual(got, want) {
					return r, fmt.Sprintf("FindAll on %q with %d groups: single %v, lists %v", in, groups, got, want)
				}
			}
		}
		m.SetMaxSteps(0)
		if _, yes, _ := m.Search(input, 0, -1); yes != (r.search != nil) {
			return r, "Search without positions disagrees"
		}
		if _, yes, _ := m.Full(input, -1); yes != (r.full != nil) {
			return r, "Full without positions disagrees"
		}
		// To samo od środka napisu: kontekst kotwic na pozycji startu.
		for from := 1; from <= len(input) && from < 4; from++ {
			_, a, _ := m.Search(input, from, 0)
			if _, b, _ := m.Search(input, from, -1); a != b {
				return r, fmt.Sprintf("Search from %d without positions disagrees", from)
			}
		}
		if int64(m.Peak()) > p.Cost {
			return r, fmt.Sprintf("%d states at one position, the cost of the program is %d", m.Peak(), p.Cost)
		}
		// Ten sam program bez automatu: pytanie bez pozycji idzie wtedy torem bez nawrotów, z usuwaniem
		// wątków zdominowanych i ze zbiorami liczników. Także na dłuższym napisie, żeby liczniki rosły.
		plain := *p
		plain.Classes = nil
		nm := New(&plain, Limits{MaxSteps: maxSteps})
		m.SetMaxSteps(maxSteps)
		for _, in := range []string{input, input + input + input} {
			for from := 0; from <= len(in) && from < 4; from++ {
				_, want, e1 := m.Search(in, from, 0)
				_, got, e2 := nm.Search(in, from, -1)
				if e1 == nil && e2 == nil && got != want {
					return r, fmt.Sprintf("Search from %d on %q without positions and without the automaton gives %v", from, in, got)
				}
			}
			_, want, e1 := m.Full(in, 0)
			_, got, e2 := nm.Full(in, -1)
			if e1 == nil && e2 == nil && got != want {
				return r, fmt.Sprintf("Full on %q without positions and without the automaton gives %v", in, got)
			}
		}
		return r, ""
	}
	// Wymuszenie pętli z licznikiem wszędzie może przekroczyć dozwolone zagnieżdżenie liczników; takie drzewo
	// pomijamy.
	if _, cerr := prog.Compile(tree, counters); cerr != nil && cerr.Code == prog.CodeTooLarge {
		return ""
	}
	a, msg := run(counters)
	if msg != "" {
		return msg
	}
	b, msg := run(copies)
	if msg != "" {
		return msg
	}
	if overBudget {
		return ""
	}
	if !reflect.DeepEqual(a, b) {
		return fmt.Sprintf("counters give %v, copies give %v", a, b)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "" // wyrocznia nie przyjmuje wyrażenia (limit rozmiaru)
	}
	whole, err := regexp.Compile(`\A(?:` + pattern + `)\z`)
	if err != nil {
		return ""
	}
	want := result{re.FindStringSubmatchIndex(input), whole.FindStringSubmatchIndex(input), re.FindAllStringSubmatchIndex(input, -1)}
	if tr.emptyLoop {
		// Porównujemy tylko to, czy jest dopasowanie.
		if (a.search == nil) != (want.search == nil) || (a.full == nil) != (want.full == nil) {
			return fmt.Sprintf("got match %v/%v, regexp gives %v/%v", a.search != nil, a.full != nil, want.search != nil, want.full != nil)
		}
		return ""
	}
	if !same(a.search, want.search) {
		return fmt.Sprintf("Search: got %v, regexp gives %v", a.search, want.search)
	}
	if !same(a.full, want.full) {
		return fmt.Sprintf("Full: got %v, regexp gives %v", a.full, want.full)
	}
	if !reflect.DeepEqual(a.all, want.all) {
		return fmt.Sprintf("FindAll: got %v, regexp gives %v", a.all, want.all)
	}
	return ""
}

// TestDifferential porównuje dopasowania losowych drzew z pakietem regexp z Go na składni, którą oba silniki
// rozumieją.
// REQ: CORE-011, CORE-012, SAFE-002
func TestDifferential(t *testing.T) {
	n := 30000
	if testing.Short() {
		n = 3000
	}
	// GOREGEXGO_SEED i GOREGEXGO_CASES pozwalają powtórzyć test na innych drzewach.
	seed := int64(20261214)
	if v, err := strconv.ParseInt(os.Getenv("GOREGEXGO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if v, err := strconv.Atoi(os.Getenv("GOREGEXGO_CASES")); err == nil {
		n = v
	}
	g := &generator{rnd: rand.New(rand.NewSource(seed))}
	failures := 0
	for i := range n {
		g.groups = 0
		g.maxCount = []int{2, 4, 9}[i%3]
		tree := g.node(3 + i%3)
		for range 4 {
			input := g.input()
			if msg := check(tree, input); msg != "" {
				t.Errorf("case %d: %s on %q: %s", i, re2(tree), input, msg)
				if failures++; failures > 10 {
					t.Fatal("too many failures")
				}
			}
		}
	}
}

// TestLinearTime: dla wyrażeń, na których silniki z nawrotami potrzebują czasu wykładniczego albo kwadratowego,
// liczba kroków rośnie liniowo z długością napisu i mieści się w długość × Cost. Liczymy kroki, nie zegar,
// więc wynik jest ten sam na każdej maszynie.
// REQ: SAFE-001
func TestLinearTime(t *testing.T) {
	a := lit("a")
	patterns := map[string]*syntax.Node{
		"(a*)*b":            cat(star(group(1, star(a))), lit("b")),
		"(a+)+$":            cat(plus(group(1, plus(a))), eot),
		"(a|aa)+b":          cat(plus(alt(a, lit("aa"))), lit("b")),
		"(a|a)*b":           cat(star(alt(a, a)), lit("b")),
		"(a?){30}a{30}":     cat(rep(opt(a), 30, 30), rep(a, 30, 30)),
		"(.*)(.*)(.*)(.*)b": cat(group(1, star(any)), group(2, star(any)), group(3, star(any)), group(4, star(any)), lit("b")),
		"(a{1,40}){1,40}b":  cat(rep(rep(a, 1, 40), 1, 40), lit("b")),
		"^(a*a*)*$":         cat(bot, star(cat(star(a), star(a))), eot),
	}
	for name, tree := range patterns {
		for mode, opts := range map[string]prog.Options{"default": {}, "counters": counters} {
			p := compile(t, tree, opts)
			var prev int64
			sizes := []int{1000, 2000, 4000, 8000}
			if testing.Short() {
				sizes = sizes[:2]
			}
			for _, n := range sizes {
				input := strings.Repeat("a", n)
				m := New(p, Limits{})
				if _, ok, err := m.Search(input, 0, p.NumGroups); err != nil || (ok && strings.HasSuffix(name, "b")) {
					t.Fatalf("%s (%s): %v, %v", name, mode, ok, err)
				}
				steps := m.Steps()
				// Szukanie zaczyna nowy wątek na każdej pozycji, stąd n+1 pozycji.
				if bound := int64(n+1) * p.Cost; steps > bound {
					t.Errorf("%s (%s): %d steps on %d characters, the bound is %d", name, mode, steps, n, bound)
				}
				if prev > 0 && float64(steps) > 2.1*float64(prev) {
					t.Errorf("%s (%s): %d steps on %d characters, %d on half of that", name, mode, steps, n, prev)
				}
				prev = steps
			}
		}
	}
}

// FuzzMatch buduje drzewo z bajtów wejścia i porównuje dopasowania z pakietem regexp oraz oba sposoby
// kompilacji liczników ze sobą (funkcja check). Napis może zawierać bajty, które nie są poprawnym UTF-8.
func FuzzMatch(f *testing.F) {
	f.Add([]byte{17, 3, 2, 5, 9, 1, 0, 2, 0, 1}, "aabca")
	f.Add([]byte{12, 0, 15, 4, 20, 30, 1, 0, 0, 7, 2}, "a\nb\n")
	f.Add([]byte{19, 16, 5, 33, 2, 8, 0, 1, 13, 0, 3, 6}, "é😀\xffab")
	f.Add([]byte{9, 2, 15, 4, 38, 38, 0, 0, 0, 1}, strings.Repeat("ab", 40))
	f.Fuzz(func(t *testing.T, data []byte, input string) {
		if len(data) > 64 || len(input) > 96 {
			return
		}
		g := &generator{rnd: &byteSource{data}, maxCount: 40}
		tree := g.node(4)
		if msg := check(tree, input); msg != "" {
			t.Errorf("%s on %q: %s", re2(tree), input, msg)
		}
	})
}

// Napis bez znaku, bez którego dopasowania nie ma, jest rozstrzygany bez uruchamiania toru: krok za bajt.
// REQ: CORE-015
func TestRequiredCharacter(t *testing.T) {
	a := lit("a")
	input := strings.Repeat("a", 100000)
	for name, tree := range map[string]*syntax.Node{
		"(a*)*b":      cat(star(star(a)), lit("b")),
		"(a|aa)+b":    cat(plus(alt(a, lit("aa"))), lit("b")),
		`(a|aa)+\1b`:  cat(plus(group(1, alt(a, lit("aa")))), ref(1), lit("b")),
		"(a?){40}a*b": cat(rep(opt(a), 40, 40), star(a), lit("b")),
	} {
		p := compile(t, tree, prog.Options{})
		m := New(p, Limits{})
		for _, groups := range []int{-1, 0} {
			if _, ok, err := m.Search(input, 0, groups); ok || err != nil || m.Steps() != int64(len(input)) {
				t.Errorf("%s: %v, %v, %d steps", name, ok, err, m.Steps())
			}
			if _, ok, err := m.Search(input, 100, groups); ok || err != nil || m.Steps() != int64(len(input)-100) {
				t.Errorf("%s from 100: %v, %v, %d steps", name, ok, err, m.Steps())
			}
			// Znak jest, ale przed pozycją startu.
			if _, ok, err := m.Search("b"+input[:50], 1, groups); ok || err != nil || m.Steps() != 50 {
				t.Errorf("%s after the character: %v, %v, %d steps", name, ok, err, m.Steps())
			}
		}
		// Cały napis: tak samo od 64 bajtów, krótszy jest po prostu czytany.
		if _, ok, err := m.Full(input, -1); ok || err != nil || m.Steps() != int64(len(input)) {
			t.Errorf("%s, whole input: %v, %v, %d steps", name, ok, err, m.Steps())
		}
		if _, ok, err := m.Full("aab", -1); !ok || err != nil {
			t.Errorf("%s, whole short input: %v, %v", name, ok, err)
		}
		if all, err := m.FindAll(input, 0); len(all) != 0 || err != nil {
			t.Errorf("%s: FindAll %d, %v", name, len(all), err)
		}
		if _, ok, err := m.Search("xaab", 0, -1); !ok || err != nil {
			t.Errorf("%s with the character: %v, %v", name, ok, err)
		}
		// Budżet mniejszy niż napis: błąd, jak przy każdym innym przejściu przez napis.
		m.SetMaxSteps(1000)
		if _, _, err := m.Search(input, 0, -1); err == nil || err.Code != CodeBudget || m.Steps() != 1001 {
			t.Errorf("%s under a budget of 1000: %v, %d steps", name, err, m.Steps())
		}
	}
}

// Napis wymagany dłuższy niż jeden znak: tekst ma wszystkie jego znaki, ale nie ma ich obok siebie, więc
// odpowiedź pada bez uruchamiania toru, krok za bajt. Gdy napis jest, odpowiada tor.
// REQ: CORE-015
func TestRequiredString(t *testing.T) {
	lower := set('a', 'z')
	tree := cat(plus(lower), lit("@"), plus(lower), lit(".org"))
	p := compile(t, tree, prog.Options{})
	if got := strings.Join(p.Required, " "); got != ".org @" {
		t.Fatalf("required strings %q", got)
	}
	m := New(p, Limits{})
	absent := strings.Repeat("name@host.com or go. ", 5000)
	for _, groups := range []int{-1, 0} {
		if _, ok, err := m.Search(absent, 0, groups); ok || err != nil || m.Steps() != int64(len(absent)) {
			t.Errorf("groups %d: %v, %v, %d steps for %d bytes", groups, ok, err, m.Steps(), len(absent))
		}
	}
	if all, err := m.FindAll(absent, 0); len(all) != 0 || err != nil || m.Steps() != int64(len(absent)) {
		t.Errorf("FindAll: %d, %v, %d steps", len(all), err, m.Steps())
	}
	// Napis wymagany jest, ale nie w dopasowaniu: odpowiada tor i odpowiedź jest ta sama.
	if _, ok, err := m.Search(absent+".org", 0, -1); ok || err != nil || m.Steps() <= int64(len(absent)) {
		t.Errorf("with the string outside a match: %v, %v, %d steps", ok, err, m.Steps())
	}
	present := absent + "name@host.org"
	if caps, ok, err := m.Search(present, 0, 0); !ok || err != nil || caps[0] != len(absent) || caps[1] != len(present) {
		t.Errorf("with a match: %v, %v, %v", caps, ok, err)
	}
	if all, err := m.FindAll(present+" x@y.org", 0); len(all) != 2 || err != nil {
		t.Errorf("FindAll with two matches: %v, %v", all, err)
	}
}

// Pytanie bez pozycji dla dużych liczników: wątek z mniejszym licznikiem zastępuje te z większym, a pętla
// o ciele jednoznakowym ma jeden wątek na wszystkie wartości licznika. Kroki rosną liniowo z napisem.
// REQ: CORE-016, SAFE-011
func TestLargeCounterAnswers(t *testing.T) {
	r := strings.Repeat
	x, notA := lit("x"), set('a', 'a')
	notA.Set = notA.Set.Invert()
	for _, tt := range []struct {
		name  string
		tree  *syntax.Node
		input string
		full  bool
		want  bool
		steps int64 // największa dozwolona liczba kroków na bajt napisu
	}{
		{"([^a]{0,1200}){0,70}, exactly enough", rep(rep(notA, 0, 1200), 0, 70), r("b", 84000), true, true, 16},
		{"([^a]{0,1200}){0,70}, one too many", rep(rep(notA, 0, 1200), 0, 70), r("b", 84001), true, false, 16},
		{".{0,65535}b", cat(rep(any, 0, 65535), lit("b")), r("a", 70000) + "cb", false, true, 8},
		{"q.{0,65535}b, no match", cat(lit("q"), rep(any, 0, 65535), lit("b")), "b" + r("qa", 100000), false, false, 8},
		{".{0,65535}", rep(any, 0, 65535), r("a", 65535), true, true, 4},
		{".{0,65535}, one too many", rep(any, 0, 65535), r("a", 65536), true, false, 4},
		{"x{3000}", rep(x, 3000, 3000), r("x", 100000), false, true, 4},
		{"yx{3000}y, no match", cat(lit("y"), rep(x, 3000, 3000), lit("y")), "y" + r("x", 100000), false, false, 4},
		{"yx{3000,}y", cat(lit("y"), rep(x, 3000, syntax.Unbounded), lit("y")), "y" + r("x", 50000) + "y", false, true, 4},
		{"yx{3000,4000}y, too many", cat(lit("y"), rep(x, 3000, 4000), lit("y")), "y" + r("x", 4001) + "y" + r("x", 2999) + "y", false, false, 4},
		{"yx{3000,4000}y", cat(lit("y"), rep(x, 3000, 4000), lit("y")), "y" + r("x", 4001) + "y" + r("x", 3000) + "y", false, true, 4},
		{"(a|aa){1,100000}", rep(alt(lit("a"), lit("aa")), 1, 100000), r("a", 100000), true, true, 16},
		{"(a{1,5000}|b){1,5000}", rep(alt(rep(lit("a"), 1, 5000), lit("b")), 1, 5000), r("ab", 2500), true, true, 16},
		{"((a|b){0,3000}c){0,3000}", rep(cat(rep(set('a', 'b'), 0, 3000), lit("c")), 0, 3000), r("abc", 3000), true, true, 16},
	} {
		p := compile(t, tt.tree, prog.Options{})
		if p.Classes != nil {
			t.Errorf("%s: the program has an automaton, the test does not reach the counters", tt.name)
		}
		m := New(p, Limits{})
		var ok bool
		var err *Error
		if tt.full {
			_, ok, err = m.Full(tt.input, -1)
		} else {
			_, ok, err = m.Search(tt.input, 0, -1)
		}
		if ok != tt.want || err != nil {
			t.Errorf("%s on %d bytes: %v, %v", tt.name, len(tt.input), ok, err)
		}
		if m.Steps() > tt.steps*int64(len(tt.input)) || m.Peak() > 64 {
			t.Errorf("%s on %d bytes: %d steps, %d states at one position", tt.name, len(tt.input), m.Steps(), m.Peak())
		}
	}
}

// Tor z pozycjami dla programu z licznikami pyta najpierw, czy dopasowanie w ogóle jest: napis bez dopasowania
// nie dochodzi do limitu stanów, a kroki obu przejść liczą się do jednego budżetu.
// REQ: SAFE-011
func TestPositionsAskFirst(t *testing.T) {
	a := lit("a")
	tree := cat(rep(group(1, rep(a, 1, 300)), 1, 300), lit("c"))
	p := compile(t, tree, prog.Options{})
	if p.Counters == 0 {
		t.Fatal("the program has no counters")
	}
	m := New(p, Limits{})
	input := strings.Repeat("a", 10000) + "bc"
	if _, ok, err := m.Search(input, 0, -1); ok || err != nil {
		t.Fatalf("without positions: %v, %v", ok, err)
	}
	asked := m.Steps()
	if _, ok, err := m.Search(input, 0, 1); ok || err != nil || m.Steps() != asked {
		t.Errorf("Search with positions: %v, %v, %d steps, the question alone takes %d", ok, err, m.Steps(), asked)
	}
	if all, err := m.FindAll(input, 1); len(all) != 0 || err != nil || m.Steps() != asked {
		t.Errorf("FindAll: %d matches, %v, %d steps", len(all), err, m.Steps())
	}
	// Z dopasowaniem: pozycje jak dotąd, kroków więcej niż samo pytanie.
	match := strings.Repeat("a", 40) + "c"
	if _, _, err := m.Search(match, 0, -1); err != nil {
		t.Fatal(err)
	}
	asked = m.Steps()
	got, ok, err := m.Search(match, 0, 1)
	if !ok || err != nil || !same(got, []int{0, 41, 0, 40}) || m.Steps() <= asked {
		t.Errorf("Search with a match: %v, %v, %v, %d steps, the question alone takes %d", got, ok, err, m.Steps(), asked)
	}
	// Budżet obejmuje oba przejścia.
	m.SetMaxSteps(asked + 10)
	if _, _, err := m.Search(match, 0, 1); err == nil || err.Code != CodeBudget {
		t.Errorf("budget for the question only: %v", err)
	}
}
