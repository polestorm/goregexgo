package parse

import (
	"fmt"
	"strings"
	"testing"

	"github.com/polestorm/goregexgo/internal/syntax"
)

// dump zapisuje drzewo w postaci nawiasowej, ze zbiorami znaków jako listami przedziałów.
func dump(n *syntax.Node) string {
	var b strings.Builder
	var walk func(n *syntax.Node)
	list := func(name string, sub []*syntax.Node) {
		b.WriteString(name + "(")
		for i, s := range sub {
			if i > 0 {
				b.WriteByte(' ')
			}
			walk(s)
		}
		b.WriteByte(')')
	}
	walk = func(n *syntax.Node) {
		switch n.Op {
		case syntax.OpEmpty:
			b.WriteString("empty")
		case syntax.OpChar:
			b.WriteByte('[')
			for _, r := range n.Set {
				if r.Lo == r.Hi {
					fmt.Fprintf(&b, "%c", r.Lo)
				} else {
					fmt.Fprintf(&b, "%c-%c", r.Lo, r.Hi)
				}
			}
			b.WriteByte(']')
		case syntax.OpConcat:
			list("cat", n.Sub)
		case syntax.OpAlternate:
			list("alt", n.Sub)
		case syntax.OpRepeat:
			lazy := ""
			if n.Lazy {
				lazy = "?"
			}
			list(fmt.Sprintf("rep{%d,%d}%s", n.Min, n.Max, lazy), n.Sub)
		case syntax.OpGroup:
			list(fmt.Sprintf("group%d", n.Index), n.Sub)
		case syntax.OpBeginText:
			b.WriteString("bot")
		case syntax.OpEndText:
			b.WriteString("eot")
		case syntax.OpBeginLine:
			b.WriteString("bol")
		case syntax.OpEndLine:
			b.WriteString("eol")
		case syntax.OpBackref:
			fmt.Fprintf(&b, "ref%d", n.Index)
			if n.Fold {
				b.WriteString("i")
			}
		}
	}
	walk(n)
	return b.String()
}

// REQ: XP-001, XP-002, XSD-001
func TestTrees(t *testing.T) {
	xp := Options{Flavor: XPath}
	for _, tc := range []struct {
		pattern string
		opts    Options
		want    string
	}{
		{"", xp, "empty"},
		{"ab", xp, "cat([a] [b])"},
		{"a|b|", xp, "alt([a] [b] empty)"},
		{"^a$", xp, "cat(bot [a] eot)"},
		{"^a$", Options{Flavor: XPath, MultiLine: true}, "cat(bol [a] eol)"},
		{"^a$", Options{Flavor: XSD10}, "cat([^] [a] [$])"},
		{"a*?b+c??", xp, "cat(rep{0,-1}?([a]) rep{1,-1}([b]) rep{0,1}?([c]))"},
		{"a{2}b{3,}c{4,5}?", xp, "cat(rep{2,2}([a]) rep{3,-1}([b]) rep{4,5}?([c]))"},
		{"(a)(?:b)((c))", xp, "cat(group1([a]) [b] group2(group3([c])))"},
		{"(a)(b)", Options{Flavor: XSD10}, "cat([a] [b])"},
		{`(a)\1`, xp, "cat(group1([a]) ref1)"},
		{`(a)\1`, Options{Flavor: XPath, CaseInsensitive: true}, "cat(group1([Aa]) ref1i)"},
		// \10 to grupa 10, gdy istnieje; inaczej grupa 1 i cyfra 0 (F&O 5.6.1.4)
		{`(a)\10`, xp, "cat(group1([a]) ref1 [0])"},
		{"k", Options{Flavor: XPath, CaseInsensitive: true}, "[Kk\u212a]"},
		{"[a-c]", Options{Flavor: XPath, CaseInsensitive: true}, "[A-Ca-c]"},
		{"a b", Options{Flavor: XPath, Extended: true}, "cat([a] [b])"},
		{"a[ ]b", Options{Flavor: XPath, Extended: true}, "cat([a] [ ] [b])"},
		{"a.(", Options{Flavor: XPath, Literal: true}, "cat([a] [.] [(])"},
		{"a.(", Options{Flavor: XPath, Literal: true, CaseInsensitive: true}, "cat([Aa] [.] [(])"},
		{`[\d-[1-8]]`, Options{Flavor: XSD10}, ""},
		{"[a-d-[b-c]]", xp, "[ad]"},
		{`[\--\.]`, xp, "[--.]"},
		{`\s`, xp, "[\t-\n\r ]"},
	} {
		res, err := Parse(tc.pattern, tc.opts)
		if err != nil {
			t.Errorf("%q: %v", tc.pattern, err)
			continue
		}
		if got := dump(res.Tree); tc.want != "" && got != tc.want {
			t.Errorf("%q: got %s, want %s", tc.pattern, got, tc.want)
		}
	}
}

// REQ: XP-003, XP-004, SAFE-010
func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		opts    Options
		code    Code
		offset  int
	}{
		{"ab(", Options{}, CodeSyntax, 3},
		{"ab)", Options{}, CodeSyntax, 2},
		{"a b)", Options{Extended: true}, CodeSyntax, 2},
		{`ab\q`, Options{}, CodeSyntax, 3},
		{`(a)\2`, Options{}, CodeSyntax, 3},
		{"a{3,2}", Options{}, CodeSyntax, 6},
		{"a{2147483648}", Options{}, CodeTooLarge, 2},
		{"aaaa", Options{MaxPattern: 3}, CodeTooLarge, 0},
		{"((a))", Options{MaxNesting: 1}, CodeTooDeep, 2},
		{"a\xffb", Options{}, CodeSyntax, 0},
		{"a￾b", Options{}, CodeSyntax, 1},
		{"[a\x01]", Options{}, CodeSyntax, 3},
	} {
		_, err := Parse(tc.pattern, tc.opts)
		if err == nil || err.Code != tc.code || err.Offset != tc.offset {
			t.Errorf("%q: got %+v, want %s at %d", tc.pattern, err, tc.code, tc.offset)
		}
	}
	if _, err := Parse("((a))", Options{MaxNesting: 2}); err != nil {
		t.Error(err)
	}
	if _, err := Parse(strings.Repeat("(", 5000)+strings.Repeat(")", 5000), Options{MaxNesting: -1}); err != nil {
		t.Error(err)
	}
	res, _ := Parse(`(a(b))\i`, Options{})
	if fmt.Sprint(res.Parents) != "[0 1]" || !res.UsesNames || res.Backrefs {
		t.Errorf("facts: %+v", res)
	}
}

// FuzzParse: parser nie wpada w panikę, a drzewo, które oddaje, ma zbiory w postaci normalnej i poprawne
// numery grup.
// REQ: SAFE-007
func FuzzParse(f *testing.F) {
	for _, seed := range []string{"", "a|b", `^(a+)(?:b{2,3}?)\1$`, `[\p{L}-[\p{Lu}a-c]]`, `\p{IsGreek}\P{Nd}\i\C.`, "[a-a-x-x]", "[^-a]", "a{2,}{", `(((a)))\3`, "[a-z--[b]]", "a b [ ]", `\$\^`} {
		for flags := uint8(0); flags < 4; flags++ {
			f.Add(seed, flags*17)
		}
	}
	f.Fuzz(func(t *testing.T, pattern string, bits uint8) {
		opts := Options{
			Flavor: Flavor(bits & 1), DotAll: bits&2 != 0, MultiLine: bits&4 != 0, CaseInsensitive: bits&8 != 0,
			Extended: bits&16 != 0, Literal: bits&32 != 0, Names5: bits&64 != 0, MaxNesting: 200,
		}
		res, err := Parse(pattern, opts)
		if err != nil {
			if err.Offset < 0 || err.Offset > len(pattern) || err.Message == "" {
				t.Fatalf("%q: bad error %+v", pattern, err)
			}
			return
		}
		groups := 0
		var walk func(n *syntax.Node, depth int)
		walk = func(n *syntax.Node, depth int) {
			if depth > 2000 {
				t.Fatalf("%q: tree too deep", pattern)
			}
			switch n.Op {
			case syntax.OpChar:
				if !n.Set.IsNormal() {
					t.Fatalf("%q: set not normal: %v", pattern, n.Set)
				}
			case syntax.OpGroup:
				groups++
				if n.Index != groups {
					t.Fatalf("%q: group %d numbered %d", pattern, groups, n.Index)
				}
			case syntax.OpBackref:
				if n.Index < 1 || n.Index > groups {
					t.Fatalf("%q: back-reference to group %d of %d", pattern, n.Index, groups)
				}
			case syntax.OpRepeat:
				if n.Min < 0 || (n.Max != syntax.Unbounded && n.Max < n.Min) {
					t.Fatalf("%q: repeat {%d,%d}", pattern, n.Min, n.Max)
				}
			}
			for _, s := range n.Sub {
				walk(s, depth+1)
			}
		}
		walk(res.Tree, 0)
		if groups != len(res.Parents) || (opts.Flavor == XSD10 && groups != 0) {
			t.Fatalf("%q: %d groups, %d parents", pattern, groups, len(res.Parents))
		}
	})
}
