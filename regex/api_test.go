package regex

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
)

// parsePackage czyta pliki pakietu bez testów, z komentarzami.
func parsePackage(t *testing.T) (*token.FileSet, []*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return fset, files
}

// publicAPI wypisuje eksportowane deklaracje pakietu, po jednej w akapicie, bez komentarzy i bez ciał funkcji,
// w kolejności alfabetycznej tekstu. Stałe i zmienne są wypisywane pojedynczo, z typem i wartością.
func publicAPI(t *testing.T) string {
	t.Helper()
	fset, files := parsePackage(t)
	var out []string
	show := func(node any) string {
		var b bytes.Buffer
		if err := printer.Fprint(&b, fset, node); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	for _, f := range files {
		ast.FileExports(f)
		f.Comments = nil
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				d.Body, d.Doc = nil, nil
				out = append(out, show(d))
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				var typ ast.Expr // typ dziedziczony w bloku stałych z iota
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						s.Doc, s.Comment = nil, nil
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								field.Doc, field.Comment = nil, nil
							}
						}
						out = append(out, "type "+show(s))
					case *ast.ValueSpec:
						s.Doc, s.Comment = nil, nil
						if s.Type != nil {
							typ = s.Type
						}
						line := d.Tok.String() + " " + show(s)
						if s.Type == nil && len(s.Values) == 0 && typ != nil {
							line += " " + show(typ) + " (next in its block)"
						}
						out = append(out, line)
					}
				}
			}
		}
	}
	sort.Strings(out)
	return strings.Join(out, "\n\n") + "\n"
}

// REQ: API-005
func TestPublicAPI(t *testing.T) {
	const path = "../api/regex.txt"
	got := publicAPI(t)
	if os.Getenv("GOREGEXGO_UPDATE_API") != "" {
		if err := os.MkdirAll("../api", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("the public API differs from %s; if the change is intended, run the test with GOREGEXGO_UPDATE_API=1 and record it in the changelog.\n--- now:\n%s", path, got)
	}
}

// codeConstants zwraca stałe typu Code z kodu: nazwa stałej → wartość.
func codeConstants(t *testing.T) map[string]string {
	t.Helper()
	_, files := parsePackage(t)
	out := map[string]string{}
	for _, f := range files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				if id, ok := v.Type.(*ast.Ident); !ok || id.Name != "Code" {
					continue
				}
				for i, name := range v.Names {
					out[name.Name] = strings.Trim(v.Values[i].(*ast.BasicLit).Value, `"`)
				}
			}
		}
	}
	return out
}

// provoked zwraca po jednym błędzie każdego kodu, który da się wywołać przez publiczne API. CodeInternal
// oznacza usterkę biblioteki i z definicji nie ma wejścia, które go daje.
func provoked(t *testing.T) map[Code]error {
	t.Helper()
	compile := func(p string) error {
		_, err := CompileXPath(p, Flags{})
		return err
	}
	re, err := CompileXPath(`(a|aa){12000}|aab`, Flags{})
	if err != nil {
		t.Fatal(err)
	}
	_, budget := re.WithLimits(Limits{MaxStates: 64}).MatchString("b" + strings.Repeat("a", 13000))
	return map[Code]error{
		CodeSyntax:   compile(`a(b`),
		CodeTooLarge: compile(`a{2147483648}`),
		CodeTooDeep:  compile(strings.Repeat("(", 1001) + strings.Repeat(")", 1001)),
		CodeBudget:   budget,
	}
}

// REQ: API-006
func TestErrorCatalogue(t *testing.T) {
	consts := codeConstants(t)
	doc, err := os.ReadFile("../docs/errors.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]string{}
	for _, line := range strings.Split(string(doc), "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 4 || !strings.HasPrefix(strings.TrimSpace(cells[2]), "`Code") {
			continue
		}
		listed[strings.Trim(strings.TrimSpace(cells[2]), "`")] = strings.Trim(strings.TrimSpace(cells[1]), "`")
	}
	if len(consts) == 0 || len(listed) == 0 {
		t.Fatalf("found %d constants and %d rows of docs/errors.md", len(consts), len(listed))
	}
	for name, value := range consts {
		if listed[name] != value {
			t.Errorf("%s = %q is %q in docs/errors.md", name, value, listed[name])
		}
	}
	for name := range listed {
		if _, ok := consts[name]; !ok {
			t.Errorf("docs/errors.md lists %s, which the package does not have", name)
		}
	}
	errs := provoked(t)
	for name, value := range consts {
		if Code(value) == CodeInternal {
			continue
		}
		err, ok := errs[Code(value)]
		if !ok {
			t.Errorf("no input in this test provokes %s", name)
			continue
		}
		e, isError := err.(*Error)
		if !isError || e.Code != Code(value) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if e := errs[CodeSyntax].(*Error); e.Offset != 3 {
		t.Errorf("offset of the syntax error in a(b: %d, want 3", e.Offset)
	}
}

// REQ: API-007
func TestErrorMessages(t *testing.T) {
	for code, err := range provoked(t) {
		e, ok := err.(*Error)
		if !ok {
			t.Errorf("%s: got %v", code, err)
			continue
		}
		if e.Message == "" {
			t.Errorf("%s: empty message", code)
		}
		for _, r := range e.Message {
			if r < ' ' || r > '~' {
				t.Errorf("%s: message %q has a character outside printable ASCII", code, e.Message)
				break
			}
		}
		if !strings.Contains(e.Error(), string(code)) || !strings.Contains(e.Error(), e.Message) {
			t.Errorf("%s: Error() = %q does not carry the code and the message", code, e.Error())
		}
	}
	// Ten sam kod przy różnych komunikatach: wywołujący rozpoznaje błąd po kodzie, nie po tekście.
	_, a := CompileXPath(`a(b`, Flags{})
	_, b := CompileXPath(`a{2,1}`, Flags{})
	ea, eb := a.(*Error), b.(*Error)
	if ea.Code != CodeSyntax || eb.Code != CodeSyntax || ea.Message == eb.Message {
		t.Errorf("want two syntax errors with different messages, got %v and %v", a, b)
	}
}

// REQ: API-008
func TestDocumented(t *testing.T) {
	_, files := parsePackage(t)
	missing := func(what string) { t.Errorf("%s has no documentation comment", what) }
	examples := 0
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Name.IsExported() && d.Doc == nil {
					missing("func " + d.Name.Name)
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						if s.Doc == nil && d.Doc == nil {
							missing("type " + s.Name.Name)
						}
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, field := range st.Fields.List {
								for _, name := range field.Names {
									if name.IsExported() && field.Doc == nil && field.Comment == nil {
										missing(s.Name.Name + "." + name.Name)
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if name.IsExported() && s.Doc == nil && s.Comment == nil && (d.Doc == nil || d.Lparen.IsValid()) {
								missing(name.Name)
							}
						}
					}
				}
			}
		}
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "regex_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && strings.HasPrefix(fn.Name.Name, "Example") {
			examples++
		}
	}
	if examples < 2 {
		t.Errorf("%d Example functions, want one for each flavour", examples)
	}
	doc, err := os.ReadFile("doc.go")
	if err != nil || !bytes.Contains(doc, []byte("// Package regex ")) {
		t.Errorf("doc.go has no package comment (%v)", err)
	}
}

// digestCases to stały zestaw wyrażeń i napisów do skrótu wyników: oba tory, automat, liczniki małe i duże,
// flagi, znaki spoza ASCII, błędy limitów.
var digestCases = struct {
	xpath  []string
	flags  []string
	xsd    []string
	inputs []string
}{
	xpath: []string{
		`a`, `a*`, `(a|ab)(c|bcd)(d*)`, `^(\d{4})-(\d{2})-(\d{2})$`, `\p{Lu}\p{Ll}+`, `[\p{IsGreek}-[α]]+`,
		`(a*)*b`, `(a|aa){3,7}?c`, `x{3,}?y`, `(.)(.)\2\1`, `(a+)b\1`, `\s+|\S+`, `[^\i\c]+`, `(?:a|b)+?c`,
		`^.*$`, `(a{1,300}){1,300}c`, `.{0,5000}b`, `ż(ó|ł)+ć`, `\w+@\w+\.[a-z]{2,}`, `()|a`, `(a?){5}a{5}`,
	},
	flags: []string{"", "i", "s", "m", "x", "im", "q"},
	xsd: []string{
		`[A-Z]{2}\d{10}`, `-?([1-9][0-9]{0,15}|0)(\.[0-9]{1,2})?`, `\i\c*`, `([^a]{0,1200}){0,70}`, `(a|aa){1,3000}`,
		`\p{Nd}{3}-\p{L}+`, `[\-+]?[0-9]+`, `.*`, `x{3000}`, `[a-z-[aeiou]]+`,
	},
	inputs: []string{
		"", "a", "aaa", "abcd", "abbcd", "2026-12-15", "Zażółć gęślą jaźń", "αβγ ΑΒΓ", "abba xyyx", "aabaa",
		"line one\nline two\n", "user@example.org and other@host.pl", "PL1234567890", "-17.50", "x:y_z",
		strings.Repeat("a", 400), strings.Repeat("x", 3000), strings.Repeat("ab", 700) + "c", "\U0001F600 ok",
		"Å", "aaaaaaaaaa",
	},
}

// resultDigest liczy skrót wyników całego zestawu: dla każdego wyrażenia i napisu odpowiedź, pozycje, liczba
// kroków i kod błędu. workers > 1 dzieli pracę między gorutyny; wynik jest składany w stałej kolejności.
func resultDigest(t *testing.T, workers int) string {
	t.Helper()
	type compiled struct {
		name string
		re   *Regexp
		err  error
	}
	var res []compiled
	for _, p := range digestCases.xpath {
		for _, fl := range digestCases.flags {
			f, ok := ParseFlags(fl)
			if !ok {
				t.Fatalf("flags %q", fl)
			}
			re, err := CompileXPath(p, f)
			res = append(res, compiled{"xpath " + fl + " " + p, re, err})
		}
	}
	for _, p := range digestCases.xsd {
		for _, nc := range []NameChars{XML10Second, XML10Fifth} {
			re, err := CompileXSD(p, XSDOptions{NameChars: nc})
			res = append(res, compiled{fmt.Sprintf("xsd %d %s", nc, p), re, err})
		}
	}
	lines := make([]string, len(res))
	one := func(i int) {
		c := res[i]
		var b strings.Builder
		b.WriteString(c.name)
		if c.err != nil {
			fmt.Fprintf(&b, " error %s %d\n", c.err.(*Error).Code, c.err.(*Error).Offset)
			lines[i] = b.String()
			return
		}
		fmt.Fprintf(&b, " groups %d backtracks %v\n", c.re.Groups(), c.re.Backtracks())
		for _, in := range digestCases.inputs {
			ok, steps, err := c.re.MatchStringSteps(in, 0)
			fmt.Fprintf(&b, "  %v %d %v", ok, steps, errCode(err))
			all, steps, err := c.re.FindAllSteps(in, 0)
			fmt.Fprintf(&b, " %v %d %v\n", all, steps, errCode(err))
		}
		lines[i] = b.String()
	}
	if workers <= 1 {
		for i := range res {
			one(i)
		}
	} else {
		var wg sync.WaitGroup
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				// Każda gorutyna idzie w inną stronę i liczy także cudze wyrażenia, żeby te same wyrażenia
				// były w użyciu równocześnie; do wyniku trafia wiersz policzony jako ostatni.
				for k := range res {
					i := (w*7 + k*(w+1)) % len(res)
					if i%workers == w {
						one(i)
					} else if res[i].err == nil {
						_, _ = res[i].re.MatchString(digestCases.inputs[k%len(digestCases.inputs)])
					}
				}
				for i := range res {
					if i%workers == w && lines[i] == "" {
						one(i)
					}
				}
			}(w)
		}
		wg.Wait()
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "")))
	return hex.EncodeToString(sum[:])
}

func errCode(err error) Code {
	if err == nil {
		return ""
	}
	return err.(*Error).Code
}

// resultDigests: skrót wyników zestawu digestCases dla wersji Unicode. Ten sam na każdym systemie
// i architekturze; zmienia się tylko razem z zachowaniem biblioteki (wtedy z wpisem w dzienniku zmian) albo
// z wersją Unicode pakietu unicode.
var resultDigests = map[string]string{
	"15.0.0": "29c3a602ba41e06db2d028761d8dfc25b73c45afebd6a1b3c2adee7f3298a1c2", // Go 1.26
	// Go 1.27: ten sam skrót, bo zestaw nie dotyka znaków, które zmieniły się między wersjami.
	"17.0.0": "29c3a602ba41e06db2d028761d8dfc25b73c45afebd6a1b3c2adee7f3298a1c2",
}

// REQ: DET-001
func TestResultDigest(t *testing.T) {
	got := resultDigest(t, 1)
	want, ok := resultDigests[UnicodeVersion]
	if !ok {
		t.Skipf("no recorded digest for Unicode %s (digest now: %s)", UnicodeVersion, got)
	}
	if got != want {
		t.Errorf("results for Unicode %s have the digest %s, recorded %s", UnicodeVersion, got, want)
	}
}

// REQ: DET-003
func TestResultIndependentOfGoroutines(t *testing.T) {
	want := resultDigest(t, 1)
	for _, workers := range []int{1, 2, 8} {
		for round := 0; round < 2; round++ {
			if got := resultDigest(t, workers); got != want {
				t.Fatalf("%d goroutines, round %d: digest %s, alone %s", workers, round, got, want)
			}
		}
	}
}
