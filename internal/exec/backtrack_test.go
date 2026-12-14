package exec

import (
	"fmt"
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

func ref(n int) *syntax.Node  { return &syntax.Node{Op: syntax.OpBackref, Index: n} }
func refi(n int) *syntax.Node { return &syntax.Node{Op: syntax.OpBackref, Index: n, Fold: true} }

var word = syntax.Char(charset.Set{{Lo: 'A', Hi: 'Z'}, {Lo: 'a', Hi: 'z'}, {Lo: 0xC0, Hi: 0x24F}})

// REQ: CORE-009
func TestBackreferences(t *testing.T) {
	digit := set('0', '9')
	for _, tc := range []struct {
		name  string
		tree  *syntax.Node
		input string
		want  string // wynik Search; "no" to brak dopasowania
	}{
		{`(a)\1`, cat(group(1, lit("a")), ref(1)), "xaab", "[1 3 1 2]"},
		{`(a)\1`, cat(group(1, lit("a")), ref(1)), "abab", "no"},
		{`(\w+) \1`, cat(group(1, plus(word)), lit(" "), ref(1)), "the cat cat sat", "[4 11 4 7]"},
		{`(\w+)\1`, cat(group(1, plus(word)), ref(1)), "abcabcabc", "[0 6 0 3]"},
		{`^(\w*)\1$`, cat(bot, group(1, star(word)), ref(1), eot), "abab", "[0 4 0 2]"},
		{`^(\w*)\1$`, cat(bot, group(1, star(word)), ref(1), eot), "aba", "no"},
		// grupa, która nie brała udziału, daje napis pusty (F&O 5.6.1)
		{`(?:(a)|b)\1c`, cat(alt(group(1, lit("a")), lit("b")), ref(1), lit("c")), "bc", "[0 2 -1 -1]"},
		{`(?:(a)|b)\1c`, cat(alt(group(1, lit("a")), lit("b")), ref(1), lit("c")), "aac", "[0 3 0 1]"},
		{`(a)?\1b`, cat(opt(group(1, lit("a"))), ref(1), lit("b")), "b", "[0 1 -1 -1]"},
		// grupa w pętli: ostatnie powtórzenie
		{`(?:(a|b)x)+\1`, cat(plus(cat(group(1, set('a', 'b')), lit("x"))), ref(1)), "axbxb", "[0 5 2 3]"},
		{`(?:(a|b)x)+\1`, cat(plus(cat(group(1, set('a', 'b')), lit("x"))), ref(1)), "axbxa", "no"},
		// flaga i
		{`(?i)(ab)\1`, cat(group(1, lit("ab")), refi(1)), "abAB", "[0 4 0 2]"},
		{`(ab)\1`, cat(group(1, lit("ab")), ref(1)), "abAB", "no"},
		{`(?i)(é)\1`, cat(group(1, word), refi(1)), "éÉ", "[0 4 0 2]"},
		{`(?i)(k)\1`, cat(group(1, any), refi(1)), "k\u212a", "[0 4 0 1]"},
		// dwie grupy, odwołanie do wcześniejszego odwołania
		{`(a+)(b+)\2\1`, cat(group(1, plus(lit("a"))), group(2, plus(lit("b"))), ref(2), ref(1)), "aabbbbaa", "[0 8 0 2 2 4]"},
		{`(a+)(b+)\2\1`, cat(group(1, plus(lit("a"))), group(2, plus(lit("b"))), ref(2), ref(1)), "aabba", "[1 5 1 2 2 3]"},
		{`(a+)(b+)\2\1`, cat(group(1, plus(lit("a"))), group(2, plus(lit("b"))), ref(2), ref(1)), "aabbba", "no"},
		// odwołanie w pętli i pętla o pustym ciele
		{`(a)(?:\1)*b`, cat(group(1, lit("a")), star(ref(1)), lit("b")), "aaaab", "[0 5 0 1]"},
		{`(a*)(?:\1)*b`, cat(group(1, star(lit("a"))), star(ref(1)), lit("b")), "b", "[0 1 0 0]"},
		{`(a*)(?:\1){2,}b`, cat(group(1, star(lit("a"))), rep(ref(1), 2, syntax.Unbounded), lit("b")), "aaab", "[0 4 0 1]"},
		{`(|a)+?\1b`, cat(lazy(group(1, alt(empty, lit("a"))), 1, syntax.Unbounded), ref(1), lit("b")), "aab", "[0 3 0 1]"},
		// przypadki QT3
		{`^(\d{2,})a\1$`, cat(bot, group(1, rep(digit, 2, syntax.Unbounded)), lit("a"), ref(1), eot), "22a22", "[0 5 0 2]"},
		{`^(\d){0,2}a\1$`, cat(bot, rep(group(1, digit), 0, 2), lit("a"), ref(1), eot), "33a34", "no"},
		{`^(\d*){2,}a\1$`, cat(bot, rep(group(1, star(digit)), 2, syntax.Unbounded), lit("a"), ref(1), eot), "333a334", "no"},
	} {
		p := compile(t, tc.tree, prog.Options{})
		if !p.Backtrack {
			t.Fatalf("%s: not a backtracking program", tc.name)
		}
		caps, ok, err := New(p, Limits{}).Search(tc.input, 0, p.NumGroups)
		got := "no"
		if ok {
			got = fmt.Sprint(caps)
		}
		if err != nil || got != tc.want {
			t.Errorf("%s on %q: got %s, %v; want %s", tc.name, tc.input, got, err, tc.want)
		}
		want, known := refSearch(tc.tree, tc.input, 0, p.NumGroups, false)
		if wantText := fmt.Sprint(want); known && ok && wantText != got {
			t.Errorf("%s on %q: got %s, the reference gives %s", tc.name, tc.input, got, wantText)
		}
	}
}

// REQ: CORE-009, CORE-010
func TestBackreferenceFindAll(t *testing.T) {
	p := compile(t, cat(group(1, word), ref(1)), prog.Options{})
	m := New(p, Limits{})
	all, err := m.FindAll("aabbcdee", p.NumGroups)
	if got := fmt.Sprint(all); err != nil || got != "[[0 2 0 1] [2 4 2 3] [6 8 6 7]]" {
		t.Errorf("got %s, %v", got, err)
	}
	if _, ok, _ := m.Full("aa", -1); !ok {
		t.Error("Full on aa")
	}
	if _, ok, _ := m.Full("aab", -1); ok {
		t.Error("Full on aab")
	}
	if caps, ok, _ := m.Search("xaa", 0, 0); !ok || fmt.Sprint(caps) != "[1 3]" {
		t.Errorf("Search with the whole match only: %v", caps)
	}
}

// Wyczerpanie budżetu kroków albo stosu daje błąd, nigdy odpowiedź „nie pasuje”. Liczymy kroki, nie zegar.
// REQ: SAFE-003, SAFE-004
func TestBacktrackBudget(t *testing.T) {
	a := lit("a")
	// (a|aa)+\1c na samych literach a: wykładniczo wiele podziałów
	tree := cat(plus(group(1, alt(a, lit("aa")))), ref(1), lit("c"))
	p := compile(t, tree, prog.Options{})
	m := New(p, Limits{})
	if _, ok, err := m.Search(strings.Repeat("a", 12)+"c", 0, 0); !ok || err != nil {
		t.Errorf("short input: %v, %v", ok, err)
	}
	// Znak c na początku: bez niego odpowiedź daje sam brak znaku wymaganego.
	long := "c" + strings.Repeat("a", 200)
	_, ok, err := m.Search(long, 0, 0)
	if ok || err == nil || err.Code != CodeBudget {
		t.Fatalf("long input: %v, %v", ok, err)
	}
	if steps := m.Steps(); steps > DefaultBacktrackSteps+400 {
		t.Errorf("%d steps, the budget is %d", steps, DefaultBacktrackSteps)
	}
	small := New(p, Limits{MaxSteps: 1000})
	if _, _, err := small.Search(long, 0, 0); err == nil || small.Steps() > 1400 {
		t.Errorf("budget of 1000 steps: %v after %d steps", err, small.Steps())
	}
	// Budżet obejmuje całe FindAll, nie każde szukanie osobno.
	pair := compile(t, cat(group(1, a), ref(1)), prog.Options{})
	input := strings.Repeat("aa", 2000)
	if all, err := New(pair, Limits{}).FindAll(input, 1); err != nil || len(all) != 2000 {
		t.Errorf("FindAll: %d matches, %v", len(all), err)
	}
	limited := New(pair, Limits{MaxSteps: 5000})
	if _, _, err := limited.Search(input, 0, 0); err != nil {
		t.Errorf("one search within the budget: %v", err)
	}
	if _, err := limited.FindAll(input, 1); err == nil || err.Code != CodeBudget {
		t.Errorf("FindAll over the budget: %v", err)
	}
	// Bez budżetu kroków pracę kończy limit stosu: (.)* zostawia wpisy na każdym znaku.
	deep := compile(t, cat(star(group(1, any)), ref(1), lit("c")), prog.Options{})
	if _, _, err := New(deep, Limits{MaxSteps: -1}).Search("c"+strings.Repeat("a", 600000), 0, 0); err == nil || err.Code != CodeBudget {
		t.Errorf("stack limit: %v", err)
	}
}

type trackResult struct {
	search, full []int
	all          [][]int
}

// runTrack wykonuje drzewo jednym torem; skipped oznacza limit kompilacji albo budżet.
func runTrack(tree *syntax.Node, input string, opts prog.Options) (r trackResult, skipped bool, msg string) {
	p, cerr := prog.Compile(tree, opts)
	if cerr != nil {
		if cerr.Code == prog.CodeTooLarge {
			return r, true, ""
		}
		return r, false, "compile: " + cerr.Error()
	}
	m := New(p, Limits{MaxSteps: 1 << 21})
	var ok bool
	var err *Error
	if r.search, ok, err = m.Search(input, 0, p.NumGroups); err != nil {
		return r, err.Code == CodeBudget, err.Error()
	} else if !ok {
		r.search = nil
	}
	if r.full, ok, err = m.Full(input, p.NumGroups); err != nil {
		return r, err.Code == CodeBudget, err.Error()
	} else if !ok {
		r.full = nil
	}
	if r.all, err = m.FindAll(input, p.NumGroups); err != nil {
		return r, err.Code == CodeBudget, err.Error()
	}
	if _, yes, _ := m.Search(input, 0, -1); yes != (r.search != nil) {
		return r, false, "Search without positions disagrees"
	}
	return r, false, ""
}

// checkTracks porównuje tor z nawrotami z interpreterem wzorcowym, a dla drzewa bez odwołań także z torem bez
// nawrotów. Zwraca opis pierwszej różnicy albo napis pusty.
func checkTracks(tree *syntax.Node, input string, refs bool) string {
	bt, skipped, msg := runTrack(tree, input, prog.Options{Backtrack: true})
	if skipped {
		return ""
	}
	if msg != "" {
		return "backtracking: " + msg
	}
	if !refs {
		nfa, skipped, msg := runTrack(tree, input, prog.Options{})
		if msg != "" && !skipped {
			return "no backtracking: " + msg
		}
		if !skipped && !reflect.DeepEqual(bt, nfa) {
			return fmt.Sprintf("backtracking gives %v, no backtracking gives %v", bt, nfa)
		}
	}
	groups := groupCount(tree)
	if want, known := refSearch(tree, input, 0, groups, false); known && bt.search != nil != (want != nil) || known && want != nil && !same(bt.search, want) {
		return fmt.Sprintf("Search: backtracking gives %v, the reference gives %v", bt.search, want)
	}
	if want, known := refSearch(tree, input, 0, groups, true); known && bt.full != nil != (want != nil) || known && want != nil && !same(bt.full, want) {
		return fmt.Sprintf("Full: backtracking gives %v, the reference gives %v", bt.full, want)
	}
	if len(bt.all) > 0 && bt.search != nil && !same(bt.all[0], bt.search) && bt.search[1] > bt.search[0] {
		return fmt.Sprintf("FindAll starts with %v, Search gives %v", bt.all[0], bt.search)
	}
	return ""
}

func groupCount(n *syntax.Node) int {
	count := 0
	if n.Op == syntax.OpGroup {
		count = n.Index
	}
	for _, sub := range n.Sub {
		count = max(count, groupCount(sub))
	}
	return count
}

func trackCases(t *testing.T, refs bool, n int) {
	seed := int64(20261214)
	if v, err := strconv.ParseInt(os.Getenv("GOREGEXGO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if v, err := strconv.Atoi(os.Getenv("GOREGEXGO_CASES")); err == nil {
		n = v
	}
	if testing.Short() {
		n /= 10
	}
	g := &generator{rnd: rand.New(rand.NewSource(seed)), refs: refs}
	failures := 0
	for i := range n {
		g.groups = 0
		g.maxCount = []int{2, 4, 9}[i%3]
		tree := g.node(3 + i%3)
		for range 4 {
			input := g.input()
			if msg := checkTracks(tree, input, refs); msg != "" {
				t.Errorf("case %d: %s on %q: %s", i, show(tree), input, msg)
				if failures++; failures > 10 {
					t.Fatal("too many failures")
				}
			}
		}
	}
}

// show zapisuje drzewo jak re2, z odwołaniami jako \N (i \N z flagą i jako (?i:\N)).
func show(n *syntax.Node) string {
	if n.Op == syntax.OpBackref {
		if n.Fold {
			return fmt.Sprintf(`(?i:\%d)`, n.Index)
		}
		return fmt.Sprintf(`\%d`, n.Index)
	}
	if len(n.Sub) == 0 {
		return re2(n)
	}
	// Zapis poddrzew przez re2 gubi odwołania, więc składamy węzeł sami.
	parts := make([]string, len(n.Sub))
	for i, sub := range n.Sub {
		parts[i] = show(sub)
	}
	switch n.Op {
	case syntax.OpConcat:
		return "(?:" + strings.Join(parts, "") + ")"
	case syntax.OpAlternate:
		return "(?:" + strings.Join(parts, "|") + ")"
	case syntax.OpGroup:
		return "(" + parts[0] + ")"
	case syntax.OpRepeat:
		max := strconv.Itoa(n.Max)
		if n.Max == syntax.Unbounded {
			max = ""
		}
		q := fmt.Sprintf("{%d,%s}", n.Min, max)
		if n.Lazy {
			q += "?"
		}
		return "(?:" + parts[0] + ")" + q
	}
	return "?"
}

// TestTracksAgree: na losowych drzewach bez odwołań oba tory dają te same pozycje całości i grup, zgodne
// z interpreterem wzorcowym.
// REQ: CORE-003
func TestTracksAgree(t *testing.T) { trackCases(t, false, 30000) }

// TestBackreferenceDifferential: na losowych drzewach z odwołaniami tor z nawrotami zgadza się z interpreterem
// wzorcowym.
// REQ: CORE-009
func TestBackreferenceDifferential(t *testing.T) { trackCases(t, true, 30000) }

// FuzzTracks buduje drzewo z bajtów wejścia (z odwołaniami albo bez) i porównuje tory oraz interpreter wzorcowy.
func FuzzTracks(f *testing.F) {
	f.Add([]byte{19, 3, 0, 7, 1, 0, 0, 2}, "aa", true)
	f.Add([]byte{9, 2, 19, 16, 0, 4, 0, 7, 1, 0, 1, 3}, "abAB", true)
	f.Add([]byte{17, 3, 2, 5, 9, 1, 0, 2, 0, 1}, "aabca", false)
	f.Add([]byte{15, 0, 6, 0, 16, 1, 12, 0, 6, 3, 1}, "a\nb", false)
	f.Fuzz(func(t *testing.T, data []byte, input string, refs bool) {
		if len(data) > 64 || len(input) > 24 {
			return
		}
		g := &generator{rnd: &byteSource{data}, maxCount: 12, refs: refs}
		tree := g.node(4)
		if msg := checkTracks(tree, input, refs); msg != "" {
			t.Errorf("%s on %q: %s", show(tree), input, msg)
		}
	})
}
