package regex

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func mustXPath(t testing.TB, pattern, flags string) *Regexp {
	t.Helper()
	f, ok := ParseFlags(flags)
	if !ok {
		t.Fatalf("flags %q", flags)
	}
	re, err := CompileXPath(pattern, f)
	if err != nil {
		t.Fatalf("%q %q: %v", pattern, flags, err)
	}
	return re
}

func match(t testing.TB, re *Regexp, s string) bool {
	t.Helper()
	ok, err := re.MatchString(s)
	if err != nil {
		t.Fatalf("on %q: %v", s, err)
	}
	return ok
}

func code(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// Przypadki przeniesione z goxpath3go (internal/xregex), w tym przykłady z F&O 5.6.2 i 5.6.3.
// REQ: XP-001, XP-002
func TestXPathMatch(t *testing.T) {
	for _, tc := range []struct {
		pattern, flags, input string
		want                  bool
	}{
		{"bra", "", "abracadabra", true},
		{"^a.*a$", "", "abracadabra", true},
		{"^bra", "", "abracadabra", false},
		{"Kaum.*krähen", "", "Kaum\nkrähen", false},
		{"Kaum.*krähen", "s", "Kaum\nkrähen", true},
		{"^b$", "m", "a\nb\nc", true},
		{"^b$", "", "a\nb\nc", false},
		// F&O 5.6.2: ^ nie pasuje po znaku nowego wiersza, który kończy napis.
		{`\n^`, "m", "a\n", false},
		{`\n^`, "m", "a\nb", true},
		{`\n$`, "m", "a\n", true},
		{"kiki", "i", "KIKI", true},
		{"[A-Z]", "i", "K", true},
		{"[A-Z-[IO]]", "i", "i", false},
		{"[A-Z-[IO]]", "i", "b", true},
		{"[^Q]", "i", "q", false},
		{`\p{Lu}`, "i", "a", false},
		{"hello world", "x", "helloworld", true},
		{"hello[ ]world", "x", "helloworld", false},
		{`hello\ sworld`, "x", "hello world", true},
		{"hello world", "x", "hello world", false},
		{".*", "q", "abcd", false},
		{"B. OBAMA", "iq", "Mr. B. Obama", true},
		{"", "q", "abc", true},
		{`^\i\c*$`, "", "a:b-1", true},
		{`^\i\c*$`, "", "1a", false},
		{`^\d+$`, "", "٣٤", true},
		{`^\w+$`, "", "a1é", true},
		{`^\w+$`, "", "a_1", false},
		{`^\w+$`, "", "a b", false},
		{`^[\s-[\n]]+$`, "", " \t", true},
		{`^\p{IsBasicLatin}+$`, "", "abc", true},
		{`^\p{IsGreek}+$`, "", "αβγ", true},
		{`^\P{IsGreekandCoptic}+$`, "", "αβγ", false},
		{`^[a-c-]+$`, "", "a-c", true},
		{`^[-a]+$`, "", "-a", true},
		{`^[a-a-x-x]+$`, "", "a-x", true},
		{`^[0-9-.]+$`, "", "1-2.3", true},
		{`^a{2,3}?$`, "", "aaa", true},
		{`^(?:ab)+$`, "", "abab", true},
		{`^a{1200}$`, "", strings.Repeat("a", 1200), true},
		{`^a{1200}$`, "", strings.Repeat("a", 1201), false},
		{`^\$\^\{\}$`, "", "$^{}", true},
		{"", "", "abc", true},
		{"a|", "", "", true},
		// odwołania wsteczne (F&O 5.6.1)
		{`(a)\1`, "", "xaax", true},
		{`^(\w+) \1$`, "", "hey hey", true},
		{`^(\w+) \1$`, "", "hey hex", false},
		{`^(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)\10$`, "", "abcdefghijj", true},
		{`^(a)\10$`, "", "aa0", true},
		{`^(ab)\1$`, "i", "abAB", true},
		{`^(ab)\1$`, "", "abAB", false},
		{`^(?:(a)|b)\1c$`, "", "bc", true},
		{`^((a)|\2)*$`, "", "aa", true},
		// QT3 cbcl-matches-038: licznik, którego pakiet regexp nie przyjmuje.
		{"a{2147483647}", "", "aaa", false},
	} {
		if got := match(t, mustXPath(t, tc.pattern, tc.flags), tc.input); got != tc.want {
			t.Errorf("%q %q on %q: got %v", tc.pattern, tc.flags, tc.input, got)
		}
	}
}

// REQ: XP-003, XP-004, API-006
func TestXPathErrors(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		code    Code
	}{
		{"(", CodeSyntax}, {")", CodeSyntax}, {"a**", CodeSyntax}, {"[", CodeSyntax}, {"[]", CodeSyntax}, {"[z-a]", CodeSyntax},
		{`\q`, CodeSyntax}, {`\p{IsNoSuchBlock}`, CodeSyntax}, {`\p{Xx}`, CodeSyntax}, {"a{2,1}", CodeSyntax}, {"a{", CodeSyntax},
		{"a{1", CodeSyntax}, {"{1}", CodeSyntax}, {"a}", CodeSyntax}, {"]", CodeSyntax}, {"(?=a)", CodeSyntax}, {`[\1]`, CodeSyntax},
		{`\1`, CodeSyntax}, {`(a\1)`, CodeSyntax}, {`(a)\2`, CodeSyntax}, {"[a[b]", CodeSyntax}, {"a\xff", CodeSyntax}, {"a\x00", CodeSyntax},
		{"a{99999999999999999999}", CodeTooLarge}, {"a{2147483648}", CodeTooLarge},
		{strings.Repeat("(", 1001) + strings.Repeat(")", 1001), CodeTooDeep},
		{"(((((((((a{5000}){5000}){5000}){5000}){5000}){5000}){5000}){5000}){5000})", CodeTooLarge},
	} {
		_, err := CompileXPath(tc.pattern, Flags{})
		if code(err) != tc.code {
			t.Errorf("%q: got %v, want %s", tc.pattern, err, tc.code)
		}
	}
	// Wyrażenia, które wariant na pakiecie regexp odrzucał z powodu rozmiaru, kompilują się (ADR 0002).
	for _, pattern := range []string{"(a{1000}){1000}", "((a{1000}){1000}){1000}", "(?:(?:a{1000}){1000}){1000}"} {
		if _, err := CompileXPath(pattern, Flags{}); err != nil {
			t.Errorf("%q: %v", pattern, err)
		}
	}
	if _, ok := ParseFlags("smixqz"); ok {
		t.Error("flag z accepted")
	}
	_, err := CompileXPath("ab[c", Flags{})
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeSyntax || e.Offset != 4 || !strings.Contains(e.Error(), "syntax") {
		t.Errorf("got %#v", err)
	}
}

// REQ: CORE-010, API-009
func TestFindAll(t *testing.T) {
	re := mustXPath(t, "(ab)|(a)", "")
	all, err := re.FindAll("abcda")
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(all); got != "[[0 2 0 2 -1 -1] [4 5 -1 -1 4 5]]" || re.Groups() != 2 || re.Parent(2) != 0 {
		t.Errorf("got %s, %d groups", got, re.Groups())
	}
	if empty, err := re.MatchesEmpty(); empty || err != nil {
		t.Errorf("MatchesEmpty: %v, %v", empty, err)
	}
	if empty, _ := mustXPath(t, "a*?", "").MatchesEmpty(); !empty {
		t.Error("a*? does not match the empty string")
	}
	if empty, _ := mustXPath(t, "^$", "").MatchesEmpty(); !empty {
		t.Error("^$ does not match the empty string")
	}
	nested := mustXPath(t, "((a)(b(c)))(d)", "")
	if got := fmt.Sprint(nested.Parent(1), nested.Parent(2), nested.Parent(3), nested.Parent(4), nested.Parent(5)); got != "0 1 1 3 0" {
		t.Errorf("parents: %s", got)
	}
	all, _ = nested.FindAll("xabcd")
	if got := fmt.Sprint(all); got != "[[1 5 1 4 1 2 2 4 3 4 4 5]]" {
		t.Errorf("nested groups: %s", got)
	}
	// Przykłady z F&O 5.6.4 i 5.6.5: pierwsza alternatywa wygrywa.
	all, _ = mustXPath(t, "(ab)|(a)", "").FindAll("abracadabra")
	if got := fmt.Sprint(all); got != "[[0 2 0 2 -1 -1] [3 4 -1 -1 3 4] [5 6 -1 -1 5 6] [7 9 7 9 -1 -1] [10 11 -1 -1 10 11]]" {
		t.Errorf("abracadabra: %s", got)
	}
	all, _ = mustXPath(t, "a.*?a", "").FindAll("abracadabra")
	if got := fmt.Sprint(all); got != "[[0 4] [5 8]]" {
		t.Errorf("a.*?a: %s", got)
	}
}

type xsdCase struct {
	pattern string
	match   []string
	noMatch []string
}

func runXSD(t *testing.T, cases []xsdCase) {
	t.Helper()
	for _, c := range cases {
		re, err := CompileXSD(c.pattern, XSDOptions{})
		if err != nil {
			t.Errorf("%q: %v", c.pattern, err)
			continue
		}
		for _, s := range c.match {
			if !match(t, re, s) {
				t.Errorf("%q should match %q", c.pattern, s)
			}
		}
		for _, s := range c.noMatch {
			if match(t, re, s) {
				t.Errorf("%q should not match %q", c.pattern, s)
			}
		}
	}
}

func rejectXSD(t *testing.T, patterns ...string) {
	t.Helper()
	for _, bad := range patterns {
		if _, err := CompileXSD(bad, XSDOptions{}); code(err) != CodeSyntax {
			t.Errorf("%q: got %v, want a syntax error", bad, err)
		}
	}
}

// Przypadki odmiany XSD przeniesione z goxsdgo (internal/regex).
// REQ: XSD-001
func TestXSDSyntax(t *testing.T) {
	runXSD(t, []xsdCase{
		{"A.*Z", []string{"AZ", "AbcZ"}, []string{"xAZ", "AZx", "A\nZ"}},
		{".*AAA.*", []string{"AAA", "xAAAy"}, []string{"AA"}},
		{"", []string{""}, []string{"a"}},
		{"a|", []string{"a", ""}, []string{"b"}},
		{"a?", []string{"", "a"}, []string{"aa"}},
		{"a*", []string{"", "aaaa"}, []string{"b"}},
		{"a+", []string{"a", "aa"}, []string{""}},
		{"a{3}", []string{"aaa"}, []string{"aa", "aaaa"}},
		{"a{2,}", []string{"aa", "aaaaa"}, []string{"a"}},
		{"a{1,2}", []string{"a", "aa"}, []string{"", "aaa"}},
		{"a{0,0}", []string{""}, []string{"a"}},
		// {0,} to dowolnie wiele powtórzeń, nie zero (błąd znaleziony w tłumaczu goxsdgo przez porównanie z tym silnikiem)
		{"a{0,}", []string{"", "a", "aaa"}, []string{"b"}},
		{"(a+|b){0,}", []string{"", "a", "ab", "bb"}, []string{"c"}},
		{"(a{2}){0,}", []string{"", "aa", "aaaa"}, []string{"a", "aaa"}},
		{"x[0-9]{0,}", []string{"x", "x1", "x123"}, []string{"1"}},
		{"(ab){2}c", []string{"ababc"}, []string{"abc"}},
		// W XSD ^ i $ to zwykłe znaki, a nawiasy nie przechwytują.
		{"^a$", []string{"^a$"}, []string{"a"}},
		{`\.\?\*\+\(\)\{\}\[\]\|\\\-\^`, []string{`.?*+(){}[]|\-^`}, nil},
		{"zażółć", []string{"zażółć"}, []string{"zazolc"}},
		{"#$%&'", []string{"#$%&'"}, nil},
		{`\n\r\t`, []string{"\n\r\t"}, []string{"nrt"}},
		{`[\n\t]`, []string{"\n", "\t"}, []string{"n"}},
	})
	rejectXSD(t, "a{2,1}", "a{", "a{x}", "a{1", "a{,2}", "a**", "*a", "+", "a{1}{2}", "a)", "(a", "a]", "{", "}", "a\\",
		`\a`, `\x41`, `\0`, `\b`, `\$`, "a??", "a*?", "(?:a)", `(a)\1`)
	if re, _ := CompileXSD("(a)(b)", XSDOptions{}); re.Groups() != 0 {
		t.Errorf("groups of an XSD expression: %d", re.Groups())
	}
}

// REQ: XSD-002
func TestXSDClasses(t *testing.T) {
	runXSD(t, []xsdCase{
		{".", []string{"a", "ż", "\t", "\U00010000"}, []string{"\n", "\r", ""}},
		{`\s+`, []string{" \t\n\r"}, []string{" ", " "}},
		{`\S`, []string{"a"}, []string{" "}},
		{`\d+`, []string{"0123", "٣", "३"}, []string{"a", "²"}},
		{`\D`, []string{"a"}, []string{"5"}},
		{`\w+`, []string{"abcŻ9", "̀"}, []string{"-", " ", ".", "­"}},
		{`\W`, []string{"!", " "}, []string{"a"}},
		{`\p{Lu}`, []string{"A", "Ż"}, []string{"a"}},
		{`\p{Ll}`, []string{"a", "ż"}, []string{"A"}},
		{`\p{L}+`, []string{"Abż"}, []string{"1"}},
		{`\P{L}`, []string{"1", " "}, []string{"a"}},
		{`\p{Nd}`, []string{"7"}, []string{"Ⅶ"}},
		{`\p{Nl}`, []string{"Ⅶ"}, nil},
		{`\p{N}`, []string{"7", "Ⅶ", "½"}, []string{"a"}},
		{`\p{P}`, []string{"!", "-", "«"}, []string{"a"}},
		{`\p{Pi}`, []string{"«"}, []string{"»"}},
		{`\p{Zs}`, []string{" ", " "}, []string{"\t"}},
		{`\p{Sc}`, []string{"$", "€"}, []string{"z"}},
		{`\p{Cc}`, []string{"\t", "\x7f"}, []string{"a"}},
		{`\p{Co}`, []string{""}, []string{"a"}},
		// Cn: znaki nieprzypisane (U+0378 jest nieprzypisany w każdej wersji Unicode).
		{`\p{Cn}`, []string{"͸"}, []string{"a"}},
		{`\p{C}`, []string{"\t", "", "͸", "​"}, []string{"a"}},
		{`\p{IsBasicLatin}+`, []string{"abc~\t"}, []string{"ą"}},
		{`\p{IsLatinExtended-A}`, []string{"ą", "ł"}, []string{"a"}},
		{`\p{IsLatin-1Supplement}`, []string{"é"}, []string{"ą"}},
		{`\P{IsBasicLatin}`, []string{"ą"}, []string{"a"}},
		{`\p{IsSpecials}`, []string{"\ufeff", "�"}, []string{"a"}},
		{`\p{IsPrivateUse}`, []string{"", ""}, []string{"a", "\U000F0000", "\U00100000"}},
		{`\p{IsOldItalic}`, []string{"\U00010300"}, []string{"a"}},
		{`\p{IsCJKUnifiedIdeographsExtensionB}`, []string{"\U00020000"}, nil},
		{"[abc]", []string{"a", "c"}, []string{"d", "ab"}},
		{"[a-z]", []string{"m"}, []string{"A"}},
		{"[^a-z]", []string{"A", "1", "\n"}, []string{"m"}},
		{"[-a]", []string{"-", "a"}, []string{"b"}},
		{"[a-]", []string{"-", "a"}, []string{"b"}},
		{"[^-a]", []string{"b"}, []string{"-", "a"}},
		{"[a-z-[aeiou]]", []string{"b", "z"}, []string{"a", "e"}},
		{"[a-z-[d-w-[m]]]", []string{"a", "m", "z"}, []string{"e"}},
		{"[a-z--[b-z]]", []string{"a", "-"}, []string{"b", "z"}},
		{"[^a-z-[xyz]]", []string{"1"}, []string{"a", "x"}},
		{`[\p{L}-[\p{Lu}]]`, []string{"a"}, []string{"A", "1"}},
		{`[\d\s]`, []string{"5", " "}, []string{"a"}},
		{`[\--/]`, []string{"-", ".", "/"}, []string{","}},
		{`[\^a]`, []string{"^", "a"}, []string{"b"}},
		{`[a^]`, []string{"^", "a"}, []string{"b"}},
		{`[.]`, []string{"."}, []string{"a"}},
		{`[*+?(){}|$]`, []string{"*", "+", "?", "(", ")", "{", "}", "|", "$"}, []string{"a"}},
	})
	rejectXSD(t, `\p{Cs}`, `\p{Lx}`, `\p{}`, `\p{L`, `\pL`, `\p{l}`,
		`\p{IsBasic Latin}`, `\p{IsLatinExtended-C}`, `\p{Isbasiclatin}`, `\p{IsaA0-a9}`,
		"[]", "[^]", "[a-b-c]", "[z-a]", "[a", "[[a]]", "a[b-[c]", "[a-[b]c]", `[\w-z]`, "[a-[]", `[a-\d]`)
	// Bloki surogatów: nazwa przyjęta, zbiór pusty (goxsdgo, ADR 0005; zestaw W3C, MS-Regex reN75).
	for _, p := range []string{`\p{IsHighSurrogates}`, `\p{IsLowSurrogates}`, `\p{IsHighPrivateUseSurrogates}`} {
		re, err := CompileXSD(p, XSDOptions{})
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		if match(t, re, "a") || match(t, re, "�") {
			t.Errorf("%s matches a character", p)
		}
	}
}

// \i i \c według XML 1.0 Second Edition (domyślnie) albo Fifth Edition.
// REQ: XSD-003
func TestXSDNameChars(t *testing.T) {
	runXSD(t, []xsdCase{
		// litery z dodatku B, '_' i ':'; cyfry tylko w \c
		{`\i\c*`, []string{"a", "_x", ":x", "a-b.c", "ł1", "à"}, []string{"1a", "-a", ".a"}},
		{`\I`, []string{"1", "-"}, []string{"a", "_"}},
		{`\C`, []string{" ", "!"}, []string{"a", "1"}},
	})
	second, _ := CompileXSD(`\i`, XSDOptions{})
	fifth, _ := CompileXSD(`\i`, XSDOptions{NameChars: XML10Fifth})
	// Znaki dodane do Unicode po wersji 2.0 nie są literami w XML 1.0 2e (np. U+0221, U+04CF), a w 5e są.
	for _, c := range []string{"ȡ", "ӏ", "\U00010000"} {
		if match(t, second, c) || !match(t, fifth, c) {
			t.Errorf(`\i on %U: second edition %v, fifth edition %v`, []rune(c)[0], match(t, second, c), match(t, fifth, c))
		}
	}
	if match(t, second, "€") {
		t.Error(`\i of the second edition matches the euro sign`)
	}
	if !second.UsesNameChars() {
		t.Error("UsesNameChars")
	}
	if plain, _ := CompileXSD("abc", XSDOptions{}); plain.UsesNameChars() {
		t.Error("UsesNameChars for an expression without name classes")
	}
}

// Liczniki, które wariant na pakiecie regexp rozwijał na kopie albo odrzucał (goxsdgo, RE-011 i KI-15).
// REQ: CORE-007
func TestXSDLargeQuantifiers(t *testing.T) {
	a := func(c string, n int) string { return strings.Repeat(c, n) }
	runXSD(t, []xsdCase{
		{"a{2500}", []string{a("a", 2500)}, []string{a("a", 2499), a("a", 2501)}},
		{"[0-9]{0,3000}x", []string{a("1", 3000) + "x", "x"}, []string{a("1", 3001) + "x"}},
		{"b{1500,}", []string{a("b", 4000)}, []string{a("b", 1499)}},
		{`(\d{3}){400}`, []string{a("123", 400)}, []string{a("123", 399)}},
		{`(a{2}){0,600}`, []string{a("a", 1200), ""}, []string{a("a", 1201)}},
		{"(ab){0,999990}", []string{"", a("ab", 500)}, []string{"aba"}},
		{"((a{1000}b){1000}){2}", nil, []string{"ab", a("a", 1000) + "b"}},
		{"((0|000|000|000{1111117}){73})", []string{a("0", 73)}, []string{a("0", 72)}},
		{`((a{1000}){1000}){1000}`, nil, []string{"a", a("a", 1000)}},
	})
	if _, err := CompileXSD("a{99999999999999999999}", XSDOptions{}); code(err) != CodeTooLarge {
		t.Errorf("overflowing quantifier: %v", err)
	}
}

// Wyrażenie, którego liczniki na danym napisie przekraczają limit stanów, daje błąd, a nie odpowiedź.
// REQ: SAFE-003, SAFE-008
func TestBacktracking(t *testing.T) {
	plain := mustXPath(t, "(a|aa)+b", "")
	back := mustXPath(t, `(a|aa)+\1b`, "")
	if plain.Backtracks() || !back.Backtracks() {
		t.Errorf("Backtracks: %v, %v", plain.Backtracks(), back.Backtracks())
	}
	all, err := mustXPath(t, `(\w)\1`, "").FindAll("aabbcdee")
	if got := fmt.Sprint(all); err != nil || got != "[[0 2 0 1] [2 4 2 3] [6 8 6 7]]" {
		t.Errorf("FindAll: %s, %v", got, err)
	}
	long := strings.Repeat("a", 300)
	if ok, err := back.MatchString(long + "b"); !ok || err != nil {
		t.Errorf("input with a match: %v, %v", ok, err)
	}
	// Bez dopasowania wyrażenie potrzebuje wykładniczo wielu kroków: kończy się błędem, nie odpowiedzią.
	// Litera b na początku, bo napis bez żadnego b jest rozstrzygany od razu (znak wymagany).
	ok, err := back.MatchString("b" + long)
	if ok || code(err) != CodeBudget {
		t.Errorf("default budget: %v, %v", ok, err)
	}
	if ok, steps, err := back.MatchStringSteps(long, 0); ok || err != nil || steps != int64(len(long)) {
		t.Errorf("no b in the input: %v, %d steps, %v", ok, steps, err)
	}
	if _, err := back.WithLimits(Limits{MaxSteps: 2000}).FindAll("b" + long); code(err) != CodeBudget {
		t.Errorf("small budget: %v", err)
	}
	if ok, err := plain.MatchString(long); ok || err != nil {
		t.Errorf("the same expression without the back-reference: %v, %v", ok, err)
	}
	if empty, err := mustXPath(t, `(a*)\1`, "").MatchesEmpty(); !empty || err != nil {
		t.Errorf("MatchesEmpty: %v, %v", empty, err)
	}
}

// Budżet kroków podawany na wywołanie i liczba wykonanych kroków (prośba goxpath3go: obliczenie z własnym
// budżetem odlicza od niego kroki dopasowania).
// REQ: SAFE-004
func TestStepsPerCall(t *testing.T) {
	re := mustXPath(t, "(a?){50}a{50}b", "")
	input := strings.Repeat("a", 2000)
	ok, steps, err := re.MatchStringSteps(input, 0)
	if ok || err != nil || steps < 2000 {
		t.Fatalf("no limit: %v, %d steps, %v", ok, steps, err)
	}
	if _, again, _ := re.MatchStringSteps(input, 0); again != steps {
		t.Errorf("steps differ between calls: %d and %d", steps, again)
	}
	_, used, err := re.MatchStringSteps(input, steps/2)
	if code(err) != CodeBudget || used < steps/2 || used > steps/2+1 {
		t.Errorf("half of the steps: %d used, %v", used, err)
	}
	if ok, _, err := re.MatchStringSteps(input, steps); ok || err != nil {
		t.Errorf("exactly enough steps: %v, %v", ok, err)
	}
	// Budżet wywołania nie zostaje w wyrażeniu.
	if ok, err := re.MatchString(input); ok || err != nil {
		t.Errorf("after a call with a budget: %v, %v", ok, err)
	}
	all, total, err := mustXPath(t, `(\w)\1`, "").FindAllSteps("aabbcdee", 0)
	if err != nil || len(all) != 3 || total == 0 {
		t.Errorf("FindAllSteps: %v, %d, %v", all, total, err)
	}
	if _, _, err := mustXPath(t, `(\w)\1`, "").FindAllSteps("aabbcdee", total-1); code(err) != CodeBudget {
		t.Errorf("FindAllSteps one step short: %v", err)
	}
	// Wyrażenie z odwołaniem: budżet ujemny zdejmuje domyślne 2^24 kroków.
	back := mustXPath(t, `^(\w+)\1x`, "")
	long := strings.Repeat("ab", 20000)
	if ok, _, err := back.MatchStringSteps(long, -1); ok || err != nil {
		t.Errorf("unlimited: %v, %v", ok, err)
	}
	if ok, err := back.MatchString(long); ok || err != nil {
		t.Errorf("default budget on 40 kB: %v, %v", ok, err)
	}
}

// Domyślny budżet kroków toru bez nawrotów (zgłoszenie goxpath3go: 16 s w jednym wywołaniu): wyrażenie
// z tysiącami stanów na pozycję kończy się błędem po 2^26 kroków i 32 na bajt napisu, a zwykłe wyrażenie na
// długim napisie budżetu nie dotyka.
// REQ: SAFE-004, SAFE-009
func TestDefaultStepBudget(t *testing.T) {
	plain := mustXPath(t, "(a|aa)*b|[0-9]{3}x", "")
	long := strings.Repeat("a", 4_000_000)
	if ok, steps, err := plain.MatchStringSteps(long, 0); ok || err != nil || steps > 32*int64(len(long)) {
		t.Errorf("ordinary expression on 4 MB: %v, %d steps, %v", ok, steps, err)
	}
	if testing.Short() {
		return
	}
	heavy := mustXPath(t, "(a?){500}a{500}b", "")
	input := "b" + strings.Repeat("a", 100000) // b na początku: inaczej odpowiada brak znaku wymaganego
	ok, steps, err := heavy.MatchStringSteps(input, 0)
	if want := int64(1<<26 + 32*len(input)); ok || code(err) != CodeBudget || steps < want || steps > want+1 {
		t.Errorf("heavy expression: %v, %d steps, %v", ok, steps, err)
	}
}

// Tysiąc zagnieżdżonych grup mieści się w limicie także wtedy, gdy każda grupa ma alternatywę, konkatenację
// i kwantyfikator (cztery węzły drzewa na poziom); tyle samo przyjmuje goxsdgo.
// REQ: SAFE-001
func TestNestingLimit(t *testing.T) {
	for _, shape := range [][2]string{{"(", ")"}, {"(a|b", "c)*"}, {"(a|b", "c)?"}} {
		for _, n := range []int{1000, 1001} {
			pattern := strings.Repeat(shape[0], n) + "x" + strings.Repeat(shape[1], n)
			re, err := CompileXSD(pattern, XSDOptions{})
			if n > 1000 {
				if code(err) != CodeTooDeep {
					t.Errorf("%d × %q: %v, want too-deep", n, shape, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%d × %q: %v", n, shape, err)
				continue
			}
			input := strings.Repeat("b", n) + "x" + strings.Repeat("c", n)
			if shape[0] == "(" {
				input = "x"
			}
			if ok, err := re.MatchString(input); !ok || err != nil {
				t.Errorf("%d × %q does not match: %v, %v", n, shape, ok, err)
			}
		}
	}
}

// REQ: SAFE-004, SAFE-009
func TestBudgetError(t *testing.T) {
	// Licznik dokładny: wątki z różnymi wartościami poniżej 12000 są różnymi stanami.
	re, err := CompileXSD("(a|aa){12000}|aab", XSDOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := re.MatchString("aab"); !ok || err != nil {
		t.Errorf("short input: %v, %v", ok, err)
	}
	// Po n znakach wyrażenie ma około n/2 stanów; limit 5000 stanów kończy pracę po kilkunastu tysiącach znaków.
	long := strings.Repeat("a", 20000)
	limited := re.WithLimits(Limits{MaxStates: 5000})
	ok, err := limited.MatchString(long)
	if ok || code(err) != CodeBudget {
		t.Errorf("long input: %v, %v", ok, err)
	}
	if _, err := limited.FindAll(long); code(err) != CodeBudget {
		t.Errorf("FindAll: %v", err)
	}
	if ok, err := limited.MatchString("aab"); !ok || err != nil {
		t.Errorf("short input under the limit: %v, %v", ok, err)
	}
	if _, err := re.WithLimits(Limits{MaxSteps: 100}).MatchString(long); code(err) != CodeBudget {
		t.Errorf("step budget: %v", err)
	}
	// Licznik z przedziałem: wątek z najmniejszą wartością zastępuje pozostałe, więc stanów jest kilka.
	ranged, _ := CompileXSD("(a|aa){1,2000000}b", XSDOptions{})
	small := ranged.WithLimits(Limits{MaxStates: 64})
	if ok, err := small.MatchString(long); ok || err != nil {
		t.Errorf("ranged counter, no match: %v, %v", ok, err)
	}
	if ok, err := small.MatchString(long + "b"); !ok || err != nil {
		t.Errorf("ranged counter, match: %v, %v", ok, err)
	}
	// Wyrażenie bez dużych liczników mieści się w każdym rozsądnym limicie stanów.
	plain, _ := CompileXSD("(a|aa)*b", XSDOptions{})
	if ok, err := plain.WithLimits(Limits{MaxStates: 64}).MatchString(long + "b"); !ok || err != nil {
		t.Errorf("expression without counters: %v, %v", ok, err)
	}
}

// REQ: API-010
func TestConcurrentUse(t *testing.T) {
	re := mustXPath(t, `(\d+)-(\w{2,40})`, "")
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 200 {
				s := fmt.Sprintf("x%d-ab%d", i, j)
				all, err := re.FindAll(s)
				if err != nil || len(all) != 1 || all[0][1] != len(s) {
					t.Errorf("%q: %v, %v", s, all, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func ExampleCompileXPath() {
	re, err := CompileXPath(`(\d{4})-(\d{2})`, Flags{})
	if err != nil {
		fmt.Println(err)
		return
	}
	matches, _ := re.FindAll("from 2026-11 to 2026-12")
	for _, m := range matches {
		fmt.Println(m)
	}
	// Output:
	// [5 12 5 9 10 12]
	// [16 23 16 20 21 23]
}

func ExampleCompileXSD() {
	re, err := CompileXSD(`[A-Z]{2}\d{10}`, XSDOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	ok, _ := re.MatchString("PL1234567890")
	fmt.Println(ok)
	ok, _ = re.MatchString("see PL1234567890")
	fmt.Println(ok)
	// Output:
	// true
	// false
}

// TestMeasureStateLimit mierzy, jak długo pracuje dopasowanie, zanim zadziała limit stanów (pytanie 9,
// ADR 0003). Wyrażenie ma po n znakach około n stanów, więc dla limitu L praca do błędu to około L²/2 kroków.
// Uruchamiane na życzenie: GOREGEXGO_MEASURE=1 go test ./regex -run TestMeasureStateLimit -v
func TestMeasureStateLimit(t *testing.T) {
	if os.Getenv("GOREGEXGO_MEASURE") == "" {
		t.Skip("set GOREGEXGO_MEASURE=1 to measure")
	}
	// Licznik dokładny: wątki z różnymi wartościami poniżej 12000 są różnymi stanami.
	re, err := CompileXSD("(a|aa){12000}|aab", XSDOptions{})
	if err != nil {
		t.Fatal(err)
	}
	input := strings.Repeat("a", 600000)
	for _, states := range []int{1 << 12, 1 << 13, 1 << 14, 1 << 15, 1 << 16} {
		best := time.Duration(0)
		for range 3 {
			start := time.Now()
			_, err := re.WithLimits(Limits{MaxStates: states}).MatchString(input)
			if code(err) != CodeBudget {
				t.Fatalf("limit %d: %v", states, err)
			}
			if d := time.Since(start); best == 0 || d < best {
				best = d
			}
		}
		t.Logf("MaxStates %6d: %v until the budget error (best of 3)", states, best.Round(time.Millisecond))
	}
	plain, _ := CompileXSD("(a|aa)*b", XSDOptions{})
	long := strings.Repeat("a", 2_000_000)
	start := time.Now()
	if ok, err := plain.MatchString(long); ok || err != nil {
		t.Fatal(ok, err)
	}
	t.Logf("(a|aa)*b on 2,000,000 characters, no match: %v", time.Since(start).Round(time.Millisecond))
}

// TestMeasureStepBudget mierzy, jak długo pracuje tor z nawrotami, zanim wyczerpie domyślny budżet kroków
// (ADR 0004), oraz tor bez nawrotów na pętlach o pustym ciele.
// Uruchamiane na życzenie: GOREGEXGO_MEASURE=1 go test ./regex -run TestMeasureStepBudget -v
func TestMeasureStepBudget(t *testing.T) {
	if os.Getenv("GOREGEXGO_MEASURE") == "" {
		t.Skip("set GOREGEXGO_MEASURE=1 to measure")
	}
	best := func(f func()) time.Duration {
		b := time.Duration(0)
		for range 3 {
			start := time.Now()
			f()
			if d := time.Since(start); b == 0 || d < b {
				b = d
			}
		}
		return b.Round(time.Millisecond)
	}
	for _, pattern := range []string{`(a|aa)+\1b`, `(a*)*\1b`, `(?i)(\w+)\1+$`} {
		re := mustXPath(t, strings.TrimPrefix(pattern, "(?i)"), map[bool]string{true: "i", false: ""}[strings.HasPrefix(pattern, "(?i)")])
		input := strings.Repeat("a", 5000) + "c"
		d := best(func() {
			if _, err := re.MatchString(input); code(err) != CodeBudget {
				t.Fatalf("%s: %v", pattern, err)
			}
		})
		t.Logf("%-16s 16,777,216 steps until the budget error: %v (best of 3)", pattern, d)
	}
	long := strings.Repeat("a", 1_000_000)
	for _, pattern := range []string{"(a*)*b", "(a|aa)*b", "((a*)+)+b", "a*b"} {
		re := mustXPath(t, "^"+pattern, "")
		d := best(func() {
			if ok, err := re.MatchString(long); ok || err != nil {
				t.Fatal(ok, err)
			}
		})
		t.Logf("^%-12s on 1,000,000 characters, no match, without backtracking: %v", pattern, d)
	}
}

// Bajt, który nie jest poprawnym UTF-8, czytamy jako U+FFFD. Znak U+FFFD w wyrażeniu pasuje do niego zawsze tak
// samo: na krótkim i długim napisie, także gdy jest początkiem albo częścią napisu wymaganego.
// REQ: CORE-015
func TestInvalidUTF8(t *testing.T) {
	long := strings.Repeat("a", 200)
	x, err := CompileXSD("a*\uFFFDb", XSDOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"aa\xffb", long + "\xffb", long + "\uFFFDb"} {
		if ok, err := x.MatchString(s); !ok || err != nil {
			t.Errorf("a*\\uFFFDb on %d bytes: %v, %v", len(s), ok, err)
		}
	}
	for _, p := range []string{"a\uFFFDb", "a[\uFFFDz]b", "a?\uFFFDb", "\uFFFDb"} {
		re, err := CompileXPath(p, Flags{})
		if err != nil {
			t.Fatal(err)
		}
		ok, _ := re.MatchString(long + "\xffb")
		all, _ := re.FindAll(long + "\xffb")
		if !ok || len(all) != 1 || all[0][1] != 202 {
			t.Errorf("%q: %v, %v", p, ok, all)
		}
	}
}
