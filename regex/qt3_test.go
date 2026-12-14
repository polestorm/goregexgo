package regex

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Zestaw fn/matches.re.xml z W3C QT3 uruchamiany na samym silniku, bez procesora XPath. Wyrażenia testów mają
// kilka stałych kształtów (wywołania matches, „every $s in tokenize(…) satisfies …”, not, and, ciągi po
// przecinku, let $d := codepoints-to-string(13)); poniższy czytnik rozumie dokładnie te kształty i kończy test
// błędem, gdy trafi na inny. Plik pobiera tools/fetch (testdata/sources.json).

const qt3Path = "../testdata/fetched/qt3/fn/matches.re.xml"

// qt3Known to przypadki, które dziś nie przechodzą, z przyczyną. Test pilnuje listy w obie strony.
const qt3Known = "../testdata/qt3-matches-re.known"

type qt3Case struct {
	Name string `xml:"name,attr"`
	Deps []struct {
		Type  string `xml:"type,attr"`
		Value string `xml:"value,attr"`
	} `xml:"dependency"`
	Test   string    `xml:"test"`
	Result qt3Result `xml:"result"`
}

type qt3Result struct {
	True   *struct{}   `xml:"assert-true"`
	False  *struct{}   `xml:"assert-false"`
	Error  *struct{}   `xml:"error"`
	DeepEq *string     `xml:"assert-deep-eq"`
	Type   *string     `xml:"assert-type"`
	AnyOf  []qt3Result `xml:"any-of"`
}

// applies mówi, czy przypadek dotyczy XPath 3.1 z typami XSD 1.1 (tak deklaruje się goxpath3go).
func (c *qt3Case) applies() bool {
	for _, d := range c.Deps {
		switch d.Type {
		case "spec":
			ok := false
			for _, v := range strings.Fields(d.Value) {
				if v == "XP20+" || v == "XP30+" || v == "XP31+" || v == "XP31" {
					ok = true
				}
			}
			if !ok {
				return false
			}
		case "xsd-version":
			if d.Value != "1.1" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// errUnsupported: wyrażenie jest poprawne, ale ta wersja silnika go nie wykonuje (odwołania wsteczne).
var errUnsupported = errors.New("not supported yet")

// errDynamic: błąd FORX0002 (niepoprawne wyrażenie regularne).
var errDynamic = errors.New("FORX0002")

type qt3Eval struct {
	src  string
	pos  int
	vars map[string]string
}

func (e *qt3Eval) skip() {
	for e.pos < len(e.src) && strings.ContainsRune(" \t\r\n", rune(e.src[e.pos])) {
		e.pos++
	}
}

func (e *qt3Eval) accept(tok string) bool {
	e.skip()
	if strings.HasPrefix(e.src[e.pos:], tok) {
		e.pos += len(tok)
		return true
	}
	return false
}

func (e *qt3Eval) expect(tok string) {
	if !e.accept(tok) {
		panic(fmt.Sprintf("expected %q at %d in %q", tok, e.pos, e.src))
	}
}

// str ::= piece ('||' piece)*; piece ::= literał w apostrofach albo cudzysłowach | $nazwa
func (e *qt3Eval) str() string {
	var b strings.Builder
	for {
		e.skip()
		switch c := e.src[e.pos]; c {
		case '\'', '"':
			e.pos++
			for {
				i := strings.IndexByte(e.src[e.pos:], c)
				if i < 0 {
					panic("unterminated literal in " + e.src)
				}
				b.WriteString(e.src[e.pos : e.pos+i])
				e.pos += i + 1
				if e.pos < len(e.src) && e.src[e.pos] == c { // podwojony ogranicznik to jeden znak
					b.WriteByte(c)
					e.pos++
					continue
				}
				break
			}
		case '$':
			end := e.pos + 1
			for end < len(e.src) && (e.src[end] >= 'a' && e.src[end] <= 'z') {
				end++
			}
			v, ok := e.vars[e.src[e.pos+1:end]]
			if !ok {
				panic("unknown variable in " + e.src)
			}
			b.WriteString(v)
			e.pos = end
		default:
			panic(fmt.Sprintf("expected a string at %d in %q", e.pos, e.src))
		}
		if !e.accept("||") {
			return b.String()
		}
	}
}

// seq ::= and (',' and)*
func (e *qt3Eval) seq() ([]bool, error) {
	var out []bool
	for {
		v, err := e.and()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		if !e.accept(",") {
			return out, nil
		}
	}
}

func (e *qt3Eval) and() (bool, error) {
	v, err := e.unary()
	if err != nil {
		return false, err
	}
	for e.accept("and") {
		w, err := e.unary()
		if err != nil {
			return false, err
		}
		v = v && w
	}
	return v, nil
}

func (e *qt3Eval) single() (bool, error) {
	vs, err := e.seq()
	if err != nil {
		return false, err
	}
	if len(vs) != 1 {
		panic("a sequence where one value is needed in " + e.src)
	}
	return vs[0], nil
}

func compileQT3(pattern, flags string) (*Regexp, error) {
	f, ok := ParseFlags(flags)
	if !ok {
		return nil, fmt.Errorf("FORX0001")
	}
	re, err := CompileXPath(pattern, f)
	switch code(err) {
	case "":
		return re, nil
	case CodeSyntax, CodeTooLarge, CodeTooDeep:
		return nil, fmt.Errorf("%w: %v", errDynamic, err)
	case CodeBackReference:
		return nil, fmt.Errorf("%w: %v", errUnsupported, err)
	}
	return nil, err
}

func (e *qt3Eval) unary() (bool, error) {
	switch {
	case e.accept("not"):
		e.expect("(")
		v, err := e.single()
		if err != nil {
			return false, err
		}
		e.expect(")")
		return !v, nil
	case e.accept("("):
		v, err := e.single()
		if err != nil {
			return false, err
		}
		e.expect(")")
		return v, nil
	case e.accept("matches"):
		e.expect("(")
		input := e.str()
		e.expect(",")
		pattern, flags := e.str(), ""
		if e.accept(",") {
			flags = e.str()
		}
		e.expect(")")
		re, err := compileQT3(pattern, flags)
		if err != nil {
			return false, err
		}
		return re.MatchString(input)
	case e.accept("every"):
		// every $s in tokenize(S, S) satisfies E: ciało obliczamy dla każdego elementu; wyrażenie regularne
		// w ciele jest sprawdzane także wtedy, gdy ciąg jest pusty (błąd wolno zgłosić statycznie).
		e.expect("$s")
		e.expect("in")
		e.expect("tokenize")
		e.expect("(")
		input := e.str()
		e.expect(",")
		sep := e.str()
		e.expect(")")
		e.expect("satisfies")
		parts, err := tokenize(input, sep)
		if err != nil {
			return false, err
		}
		body := e.pos
		all := true
		for i, part := range append(parts, "") {
			e.pos = body
			e.vars["s"] = part
			v, err := e.and()
			if err != nil {
				return false, err
			}
			if i < len(parts) { // ostatni obieg tylko sprawdza wyrażenia regularne w ciele
				all = all && v
			}
		}
		delete(e.vars, "s")
		return all, nil
	}
	panic(fmt.Sprintf("unexpected text at %d in %q", e.pos, e.src))
}

// tokenize dzieli napis jak fn:tokenize: separatorem jest dopasowanie wyrażenia; napis pusty daje ciąg pusty.
func tokenize(input, pattern string) ([]string, error) {
	if input == "" {
		return nil, nil
	}
	re, err := compileQT3(pattern, "")
	if err != nil {
		return nil, err
	}
	matches, err := re.FindAll(input)
	if err != nil {
		return nil, err
	}
	var parts []string
	last := 0
	for _, m := range matches {
		parts = append(parts, input[last:m[0]])
		last = m[1]
	}
	return append(parts, input[last:]), nil
}

// evalQT3 oblicza wyrażenie testu. Zwraca wartości logiczne albo błąd; kształt, którego czytnik nie zna,
// zgłasza jako problem.
func evalQT3(src string) (vals []bool, err error, problem string) {
	defer func() {
		if r := recover(); r != nil {
			problem = fmt.Sprint(r)
		}
	}()
	e := &qt3Eval{src: src, vars: map[string]string{}}
	if e.accept("let") { // let obejmuje całe wyrażenie w nawiasie, także ciąg po przecinku
		e.expect("$d")
		e.expect(":=")
		e.expect("codepoints-to-string(13)")
		e.expect("return")
		e.vars["d"] = "\r"
		e.expect("(")
		vals, err = e.seq()
		if err == nil {
			e.expect(")")
		}
	} else {
		vals, err = e.seq()
	}
	e.skip()
	if err == nil && e.pos != len(e.src) {
		problem = fmt.Sprintf("text left at %d in %q", e.pos, e.src)
	}
	return vals, err, ""
}

// verdict porównuje wynik z oczekiwaniem; pusty napis oznacza zgodność.
func (r *qt3Result) verdict(vals []bool, err error) string {
	got := fmt.Sprint(vals)
	if err != nil {
		got = err.Error()
	}
	one := func(want bool) string {
		if err == nil && len(vals) == 1 && vals[0] == want {
			return ""
		}
		return fmt.Sprintf("got %s, want %v", got, want)
	}
	switch {
	case len(r.AnyOf) > 0:
		var all []string
		for _, alt := range r.AnyOf {
			// any-of zawiera asercje jako dzieci; każde dziecko to osobna możliwość
			for _, option := range alt.options() {
				msg := option.verdict(vals, err)
				if msg == "" {
					return ""
				}
				all = append(all, msg)
			}
		}
		return strings.Join(all, "; ")
	case r.True != nil:
		return one(true)
	case r.False != nil:
		return one(false)
	case r.Error != nil:
		if errors.Is(err, errDynamic) {
			return ""
		}
		return fmt.Sprintf("got %s, want the error FORX0002", got)
	case r.DeepEq != nil:
		var want []bool
		for _, item := range strings.Split(*r.DeepEq, ",") {
			want = append(want, strings.TrimSpace(item) == "true()")
		}
		if err == nil && fmt.Sprint(vals) == fmt.Sprint(want) {
			return ""
		}
		return fmt.Sprintf("got %s, want %v", got, want)
	case r.Type != nil:
		if err == nil && len(vals) == 1 {
			return ""
		}
		return fmt.Sprintf("got %s, want one boolean", got)
	}
	return "an expectation the test reader does not know"
}

// options rozbija wynik z kilkoma asercjami (zawartość any-of) na pojedyncze.
func (r *qt3Result) options() []qt3Result {
	var out []qt3Result
	if r.True != nil {
		out = append(out, qt3Result{True: r.True})
	}
	if r.False != nil {
		out = append(out, qt3Result{False: r.False})
	}
	if r.Error != nil {
		out = append(out, qt3Result{Error: r.Error})
	}
	if r.DeepEq != nil {
		out = append(out, qt3Result{DeepEq: r.DeepEq})
	}
	if r.Type != nil {
		out = append(out, qt3Result{Type: r.Type})
	}
	return out
}

// TestQT3MatchesRE uruchamia zestaw fn/matches.re.xml (kryterium 1 z ADR 0001). GOREGEXGO_UPDATE=1 zapisuje
// listę znanych porażek od nowa.
// REQ: XP-005, XP-006
func TestQT3MatchesRE(t *testing.T) {
	f, err := os.Open(qt3Path)
	if err != nil {
		t.Skip("the QT3 test set is not fetched; run: go -C tools/fetch run . -root ../..")
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) { return input, nil } // us-ascii
	var set struct {
		Cases []qt3Case `xml:"test-case"`
	}
	if err := dec.Decode(&set); err != nil {
		t.Fatal(err)
	}

	known := map[string]string{}
	if data, err := os.ReadFile(qt3Known); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if name, reason, ok := strings.Cut(line, "\t"); ok && !strings.HasPrefix(line, "#") {
				known[name] = reason
			}
		}
	}
	failed := map[string]string{}
	applicable, passed := 0, 0
	for i := range set.Cases {
		c := &set.Cases[i]
		if !c.applies() {
			continue
		}
		applicable++
		vals, err, problem := evalQT3(c.Test)
		if problem != "" {
			t.Errorf("%s: the test reader does not understand the test: %s", c.Name, problem)
			continue
		}
		msg := c.Result.verdict(vals, err)
		if msg == "" {
			passed++
			if _, listed := known[c.Name]; listed && os.Getenv("GOREGEXGO_UPDATE") == "" {
				t.Errorf("%s passes but is listed in %s", c.Name, filepath.Base(qt3Known))
			}
			continue
		}
		reason := "wrong result"
		if errors.Is(err, errUnsupported) {
			reason = "back-reference"
		}
		failed[c.Name] = reason
		if _, listed := known[c.Name]; !listed && os.Getenv("GOREGEXGO_UPDATE") == "" {
			t.Errorf("%s: %s\n\t%s", c.Name, msg, strings.TrimSpace(c.Test))
		}
	}
	t.Logf("fn/matches.re.xml: %d test cases, %d apply to XPath 3.1 with XSD 1.1, %d pass, %d fail", len(set.Cases), applicable, passed, len(failed))
	if os.Getenv("GOREGEXGO_UPDATE") != "" {
		names := make([]string, 0, len(failed))
		for name := range failed {
			names = append(names, name)
		}
		sort.Strings(names)
		var b strings.Builder
		b.WriteString("# Test cases of fn/matches.re.xml (W3C QT3) that apply and fail. Written by\n# GOREGEXGO_UPDATE=1 go test ./regex -run TestQT3MatchesRE; do not edit.\n# test case\treason\n")
		for _, name := range names {
			fmt.Fprintf(&b, "%s\t%s\n", name, failed[name])
		}
		if err := os.WriteFile(qt3Known, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
