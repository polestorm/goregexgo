package regex

import (
	"testing"
	"unicode/utf8"
)

// FuzzCompileMatch: dowolny wzorzec i napis przechodzą przez obie odmiany bez paniki, błędy mają znane kody,
// a wyniki są spójne między MatchString i FindAll.
// REQ: SAFE-007
func FuzzCompileMatch(f *testing.F) {
	for _, seed := range [][2]string{
		{"", ""}, {"a|b", "xb"}, {`^(a+)(?:b{2,3}?)c$`, "aabbc"}, {`[\p{L}-[\p{Lu}a-c]]+`, "défg"},
		{`\p{IsGreek}\P{Nd}\i\C.`, "αx_ y"}, {"(a|aa){2,300}b", "aaaaab"}, {"^$", "\n"}, {"a*?", "aaa"},
		{`(\d*){2,}x`, "12x"}, {"(a*)*", "b"}, {"[a-z--[b]]", "-"}, {`\$\^`, "$^"},
		{`(a+)\1`, "aaaa"}, {`(a|b)*\1c`, "abbc"}, {`(?:(a)|b)\1`, "b"}, {`(\w)\1`, "aAbb"},
	} {
		for bits := uint8(0); bits < 32; bits += 7 {
			f.Add(seed[0], seed[1], bits)
		}
	}
	limits := Limits{MaxStates: 2000, MaxSteps: 200000}
	f.Fuzz(func(t *testing.T, pattern, input string, bits uint8) {
		if len(input) > 2000 || len(pattern) > 2000 {
			return
		}
		flags := Flags{DotAll: bits&1 != 0, MultiLine: bits&2 != 0, CaseInsensitive: bits&4 != 0, Extended: bits&8 != 0, Literal: bits&16 != 0}
		check := func(re *Regexp, err error, whole bool) {
			if err != nil {
				switch code(err) {
				case CodeSyntax, CodeTooLarge, CodeTooDeep:
				default:
					t.Fatalf("%q: unexpected error %v", pattern, err)
				}
				return
			}
			re = re.WithLimits(limits)
			ok, err := re.MatchString(input)
			all, ferr := re.FindAll(input)
			if err != nil || ferr != nil {
				if (err != nil && code(err) != CodeBudget) || (ferr != nil && code(ferr) != CodeBudget) {
					t.Fatalf("%q on %q: unexpected errors %v, %v", pattern, input, err, ferr)
				}
				return
			}
			if ok != (len(all) > 0) {
				t.Fatalf("%q on %q: MatchString %v, FindAll %v", pattern, input, ok, all)
			}
			if empty, err := re.MatchesEmpty(); err == nil && input == "" && empty != ok {
				t.Fatalf("%q: MatchesEmpty %v, MatchString(\"\") %v", pattern, empty, ok)
			}
			last := 0
			for i, m := range all {
				if len(m) != 2*(re.Groups()+1) {
					t.Fatalf("%q on %q: match with %d offsets", pattern, input, len(m))
				}
				if whole && (m[0] != 0 || m[1] != len(input) || len(all) != 1) {
					t.Fatalf("%q on %q: XSD match %v", pattern, input, all)
				}
				if m[0] < last || m[1] < m[0] || m[1] > len(input) || (i > 0 && m[0] == m[1] && m[0] == last) {
					t.Fatalf("%q on %q: matches %v", pattern, input, all)
				}
				last = m[1]
				for g := 0; g < len(m); g += 2 {
					lo, hi := m[g], m[g+1]
					if lo == -1 && hi == -1 {
						continue
					}
					if lo < m[0] || hi < lo || hi > m[1] {
						t.Fatalf("%q on %q: group %d of %v", pattern, input, g/2, m)
					}
					if utf8.ValidString(input) && (!utf8.ValidString(input[:lo]) || !utf8.ValidString(input[lo:hi])) {
						t.Fatalf("%q on %q: group %d of %v splits a character", pattern, input, g/2, m)
					}
				}
			}
		}
		re, err := CompileXPath(pattern, flags)
		check(re, err, false)
		re, err = CompileXSD(pattern, XSDOptions{NameChars: NameChars(bits >> 7)})
		check(re, err, true)
	})
}
