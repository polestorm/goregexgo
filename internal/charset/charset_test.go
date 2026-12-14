package charset

import (
	"math/rand"
	"reflect"
	"testing"
	"unicode/utf8"
)

func TestNormalize(t *testing.T) {
	got := Set{{'x', 'z'}, {'a', 'c'}, {'d', 'f'}, {'b', 'b'}, {'m', 'm'}}.Normalize()
	want := Set{{'a', 'f'}, {'m', 'm'}, {'x', 'z'}}
	if !reflect.DeepEqual(got, want) || !got.IsNormal() {
		t.Errorf("got %v, want %v", got, want)
	}
	if Set(nil).Normalize() != nil || !Set(nil).IsNormal() {
		t.Error("the empty set")
	}
	for _, bad := range []Set{{{'b', 'a'}}, {{'a', 'b'}, {'c', 'd'}}, {{'c', 'd'}, {'a', 'a'}}, {{-1, 3}}, {{0, utf8.MaxRune + 1}}} {
		if bad.IsNormal() {
			t.Errorf("%v reported as normal", bad)
		}
	}
}

// Działania na zbiorach sprawdzamy na małej przestrzeni kodów przeciw zwykłym tablicom logicznym.
func TestOperationsAgainstBitmaps(t *testing.T) {
	const space = 64
	rnd := rand.New(rand.NewSource(1))
	random := func() (Set, [space]bool) {
		var s Set
		var bits [space]bool
		for range rnd.Intn(6) {
			lo := rune(rnd.Intn(space))
			hi := min(lo+rune(rnd.Intn(8)), space-1)
			s = append(s, Range{lo, hi})
			for c := lo; c <= hi; c++ {
				bits[c] = true
			}
		}
		return s.Normalize(), bits
	}
	check := func(name string, s Set, want func(c int) bool) {
		t.Helper()
		if !s.IsNormal() {
			t.Fatalf("%s: %v is not normal", name, s)
		}
		for c := range space {
			if s.Contains(rune(c)) != want(c) {
				t.Fatalf("%s: %v disagrees at %d", name, s, c)
			}
		}
	}
	for range 2000 {
		a, ab := random()
		b, bb := random()
		check("set", a, func(c int) bool { return ab[c] })
		check("union", a.Union(b), func(c int) bool { return ab[c] || bb[c] })
		check("intersect", a.Intersect(b), func(c int) bool { return ab[c] && bb[c] })
		check("subtract", a.Subtract(b), func(c int) bool { return ab[c] && !bb[c] })
		inv := a.Invert()
		check("invert", inv, func(c int) bool { return !ab[c] })
		if !inv.Contains(utf8.MaxRune) || inv.Contains(utf8.MaxRune+1) || inv.Contains(-1) {
			t.Fatalf("invert of %v at the ends of the code space: %v", a, inv)
		}
	}
	if got := Of('c', 'a', 'b', 'x'); !reflect.DeepEqual(got, Set{{'a', 'c'}, {'x', 'x'}}) {
		t.Errorf("Of: %v", got)
	}
}
