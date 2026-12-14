package exec

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// answers pyta maszynę o dopasowanie bez pozycji: szukanie i cały napis, z liczbą kroków.
func answers(m *Machine, input string) [2]bool {
	_, search, _ := m.Search(input, 0, -1)
	_, full, _ := m.Full(input, -1)
	return [2]bool{search, full}
}

// Automat z tablicą przejść odpowiada tak samo jak tor bez nawrotów z pozycjami, także wtedy, gdy jego tablice
// mieszczą kilka stanów i są stale opróżniane; liczba kroków nie zależy od tego, co maszyna liczyła wcześniej
// ani od rozmiaru tablic.
// REQ: CORE-014, DET-004
func TestAutomatonAgrees(t *testing.T) {
	seed, n := int64(20261214), 20000
	if v, err := strconv.ParseInt(os.Getenv("GOREGEXGO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if testing.Short() {
		n /= 10
	}
	g := &generator{rnd: rand.New(rand.NewSource(seed))}
	built, flushed := 0, 0
	for i := range n {
		g.groups = 0
		tree := g.node(4)
		p, err := prog.Compile(tree, prog.Options{})
		if err != nil || p.Classes == nil {
			continue
		}
		built++
		warm, small := New(p, Limits{}), New(p, Limits{})
		small.dfa.memory = 64
		for range 4 {
			input := g.input()
			positions := New(p, Limits{})
			_, search, e1 := positions.Search(input, 0, 0)
			_, full, e2 := positions.Full(input, 0)
			if e1 != nil || e2 != nil {
				continue
			}
			want := [2]bool{search, full}
			fresh := New(p, Limits{})
			got := answers(fresh, input)
			_, _, _ = fresh.Search(input, 0, -1)
			steps := fresh.Steps()
			if got != want {
				t.Fatalf("case %d: %s on %q: automaton %v, positions %v", i, re2(tree), input, got, want)
			}
			for name, m := range map[string]*Machine{"warm": warm, "small tables": small} {
				if got := answers(m, input); got != want {
					t.Fatalf("case %d: %s on %q: %s automaton %v, positions %v", i, re2(tree), input, name, got, want)
				}
				if _, _, _ = m.Search(input, 0, -1); m.Steps() != steps {
					t.Fatalf("case %d: %s on %q: %s automaton took %d steps, a fresh one %d", i, re2(tree), input, name, m.Steps(), steps)
				}
			}
		}
		flushed += small.dfa.flushes
	}
	if built == 0 || flushed == 0 {
		t.Errorf("%d programs with an automaton, %d flushes: the test did not exercise them", built, flushed)
	}
}

// Budżet kroków i limit stanów działają w automacie; licznik w stanie automatu daje tę samą odpowiedź co kopie.
// REQ: SAFE-009, CORE-014
func TestAutomatonLimits(t *testing.T) {
	// (a|aa)*b na samych a: bez dopasowania, kroki rosną liniowo.
	tree := cat(star(alt(lit("a"), lit("aa"))), lit("b"))
	p := compile(t, tree, prog.Options{})
	if p.Classes == nil {
		t.Fatal("no classes")
	}
	m := New(p, Limits{})
	input := strings.Repeat("a", 10000)
	if _, ok, err := m.Full(input, -1); ok || err != nil {
		t.Fatalf("%v, %v", ok, err)
	}
	steps := m.Steps()
	if steps < 10000 || steps > 10000*p.Cost {
		t.Errorf("%d steps for 10000 characters, cost %d", steps, p.Cost)
	}
	m.SetMaxSteps(steps / 2)
	if _, _, err := m.Full(input, -1); err == nil || err.Code != CodeBudget || m.Steps() != steps/2+1 {
		t.Errorf("half of the steps: %v, %d steps", err, m.Steps())
	}
	m.SetMaxSteps(steps)
	if _, ok, err := m.Full(input, -1); ok || err != nil {
		t.Errorf("exactly enough steps: %v, %v", ok, err)
	}
	// Limit stanów mniejszy od programu: błąd, nie odpowiedź.
	wide := compile(t, cat(star(any), rep(alt(lit("a"), lit("b")), 40, 40)), prog.Options{})
	if _, _, err := New(wide, Limits{MaxStates: 20}).Search(strings.Repeat("ab", 50), 0, -1); err == nil || err.Code != CodeBudget {
		t.Errorf("state limit: %v", err)
	}
	// Pętle o pustym ciele mają liczniki w stanie automatu.
	for _, tt := range []struct {
		tree  *syntax.Node
		input string
		want  bool
	}{
		{cat(star(star(lit("a"))), lit("b")), strings.Repeat("a", 500) + "b", true},
		{cat(star(star(lit("a"))), lit("b")), strings.Repeat("a", 500), false},
		{cat(rep(opt(lit("a")), 30, 30), rep(lit("a"), 30, 30)), strings.Repeat("a", 30), true},
		{cat(rep(opt(lit("a")), 30, 30), rep(lit("a"), 30, 30)), strings.Repeat("a", 61), false},
		{rep(alt(bol, lit("a")), 3, 5), "aaaa", true},
	} {
		p := compile(t, tt.tree, prog.Options{})
		if p.Counters == 0 || p.Classes == nil {
			t.Errorf("%s: %d counters, classes %v", re2(tt.tree), p.Counters, p.Classes != nil)
			continue
		}
		if _, ok, err := New(p, Limits{}).Full(tt.input, -1); ok != tt.want || err != nil {
			t.Errorf("%s on %d characters: %v, %v", re2(tt.tree), len(tt.input), ok, err)
		}
	}
	// Duży licznik nie trafia do automatu.
	if p := compile(t, rep(lit("a"), 5000, 6000), prog.Options{}); p.Classes != nil {
		t.Error("a{5000,6000} has an automaton")
	}
}
