// Package project trzyma testy, które dotyczą całego repozytorium, a nie jednego pakietu: pokrycie wymagań,
// importy biblioteki, plik modułu i układ katalogu głównego. Testy nie używają pakietu regexp: w tym
// repozytorium służy on wyłącznie jako wyrocznia w testach silnika.
package project

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/polestorm/goregexgo"

// root to katalog główny repozytorium względem tego pakietu. Testy nie zmieniają katalogu bieżącego: pamięć
// podręczna go test zapisuje ścieżki czytanych plików względem katalogu pakietu i po zmianie katalogu nie
// zauważyłaby, że plik wymagań albo źródło się zmieniły.
var root = filepath.Join("..", "..")

// walk odwiedza pliki repozytorium ze ścieżkami względem katalogu głównego (z ukośnikami), bez katalogów
// roboczych i ukrytych.
func walk(t *testing.T, visit func(path string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "out" || rel == "testdata/fetched" || (strings.HasPrefix(d.Name(), ".") && rel != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		visit(rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// goFiles podaje pliki .go repozytorium.
func goFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	walk(t, func(path string) {
		if strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}
	})
	return files
}

// requirementIDs wyłuskuje z wiersza wszystko, co wygląda jak identyfikator wymagania: od dwóch do pięciu
// wielkich liter, łącznik i trzy cyfry, na granicach słowa.
func requirementIDs(line string) []string {
	isUpper := func(c byte) bool { return c >= 'A' && c <= 'Z' }
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	isWord := func(c byte) bool { return isUpper(c) || isDigit(c) || c == '_' || (c >= 'a' && c <= 'z') }
	var ids []string
	for i := 0; i < len(line); {
		if !isUpper(line[i]) || (i > 0 && isWord(line[i-1])) {
			i++
			continue
		}
		j := i
		for j < len(line) && isUpper(line[j]) {
			j++
		}
		k := j + 1
		for k < len(line) && k < j+4 && isDigit(line[k]) {
			k++
		}
		if n := j - i; n >= 2 && n <= 5 && j < len(line) && line[j] == '-' && k == j+4 && (k == len(line) || !isWord(line[k])) {
			ids = append(ids, line[i:k])
			i = k
			continue
		}
		i = j
	}
	return ids
}

// TestRequirementsCovered: każde przyjęte wymaganie z requirements/ ma test, a każde odwołanie „REQ:” wskazuje
// istniejące wymaganie (przyjęte albo szkic). Wiersz „Status: szkic” albo „Status: przyjęte” dotyczy tabel pod
// nim, do następnego takiego wiersza (requirements/README.md). Wzór: gozipgo (internal/project).
// REQ: API-001
func TestRequirementsCovered(t *testing.T) {
	prefixes := map[string]bool{}
	for _, line := range strings.Split(read(t, "requirements/README.md"), "\n") {
		if rest, ok := strings.CutPrefix(line, "| `"); ok {
			if name, _, ok := strings.Cut(rest, "` |"); ok {
				prefixes[name] = true
			}
		}
	}
	if len(prefixes) == 0 {
		t.Fatal("no prefixes in requirements/README.md")
	}

	accepted := map[string]bool{} // identyfikator → czy przyjęty
	var docs []string
	walk(t, func(path string) {
		if strings.HasPrefix(path, "requirements/") && strings.HasSuffix(path, ".md") && path != "requirements/README.md" {
			docs = append(docs, path)
		}
	})
	for _, doc := range docs {
		status := ""
		for _, line := range strings.Split(read(t, doc), "\n") {
			if s, ok := strings.CutPrefix(line, "Status: "); ok {
				status = strings.TrimSpace(s)
				if status != "szkic" && status != "przyjęte" {
					t.Errorf("%s: unknown status %q", doc, status)
				}
				continue
			}
			ids := requirementIDs(line)
			if len(ids) == 0 || !strings.HasPrefix(line, "| "+ids[0]+" |") {
				continue
			}
			id := ids[0]
			if !prefixes[id[:strings.IndexByte(id, '-')]] {
				t.Errorf("%s: %s has a prefix that is not in requirements/README.md", doc, id)
			}
			if status == "" {
				t.Errorf("%s: %s is defined before any Status line", doc, id)
			}
			if _, dup := accepted[id]; dup {
				t.Errorf("requirement %s is defined twice", id)
			}
			accepted[id] = status == "przyjęte"
		}
	}

	used := map[string]bool{}
	for _, f := range goFiles(t) {
		if !strings.HasSuffix(f, "_test.go") {
			continue
		}
		for _, line := range strings.Split(read(t, f), "\n") {
			// Odwołaniem jest tylko wiersz komentarza zaczynający się od „REQ:”.
			rest, ok := strings.CutPrefix(strings.TrimSpace(line), "// REQ:")
			if !ok {
				continue
			}
			for _, id := range requirementIDs(rest) {
				used[id] = true
				if _, ok := accepted[id]; !ok {
					t.Errorf("%s refers to unknown requirement %s", f, id)
				}
			}
		}
	}
	var ids []string
	for id := range accepted {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	nAccepted, nDraft := 0, 0
	for _, id := range ids {
		if !accepted[id] {
			nDraft++
			continue
		}
		nAccepted++
		if !used[id] {
			t.Errorf("accepted requirement %s has no test", id)
		}
	}
	t.Logf("requirements: %d accepted, %d draft; %d referenced by tests", nAccepted, nDraft, len(used))
}

func TestRequirementIDs(t *testing.T) {
	got := strings.Join(requirementIDs("| API-001 | x XSD-012, AB-12, ABCDEF-001, xAB-001, AB-0012 SAFE-003."), " ")
	if want := "API-001 XSD-012 SAFE-003"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestLibraryImports: kod biblioteki (wszystko poza testami i poza tools/) importuje tylko bibliotekę standardową
// i własne pakiety, a pakietów regexp i regexp/syntax nie importuje wcale (ADR 0001, pkt 1; kryterium 8).
// REQ: API-002
func TestLibraryImports(t *testing.T) {
	checked := 0
	for _, f := range goFiles(t) {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "tools/") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, read(t, f), parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(path, "/")
			switch {
			case path == "regexp" || strings.HasPrefix(path, "regexp/"):
				t.Errorf("%s imports %s: the library must not use the regexp package", f, path)
			case path == "unicode" && !strings.HasPrefix(f, "internal/unitab/"):
				// DET-002: tablice Unicode tylko przez internal/unitab
				t.Errorf("%s imports unicode: Unicode tables are reached through internal/unitab only", f)
			case path == "C":
				t.Errorf("%s uses cgo", f)
			case path == modulePath || strings.HasPrefix(path, modulePath+"/"):
			case strings.Contains(first, "."):
				t.Errorf("%s imports %s: the library has no dependencies outside the standard library", f, path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no library files found")
	}
}

// TestModuleFiles: moduł główny nie ma zależności, a każdy go.mod repozytorium (także w tools/) ma „go 1.26”.
// REQ: API-003
func TestModuleFiles(t *testing.T) {
	var mods []string
	walk(t, func(path string) {
		if path == "go.mod" || strings.HasSuffix(path, "/go.mod") {
			mods = append(mods, path)
		}
	})
	if len(mods) == 0 {
		t.Fatal("no go.mod found")
	}
	for _, mod := range mods {
		lines := strings.Split(read(t, mod), "\n")
		version := ""
		for _, line := range lines {
			if v, ok := strings.CutPrefix(line, "go "); ok {
				version = strings.TrimSpace(v)
			}
			if mod == "go.mod" && strings.HasPrefix(line, "require") {
				t.Errorf("go.mod of the library has a require directive: %q", line)
			}
		}
		// Moduł narzędzia z zależnościami może mieć „1.26.0”: tyle wymagają niektórzy kandydaci porównania,
		// a polecenie go nie przyjmuje wtedy krótszego zapisu (odstępstwo w .claude/CLAUDE.md).
		if version != "1.26" && !(version == "1.26.0" && strings.HasPrefix(mod, "tools/")) {
			t.Errorf("%s: go directive %q, want 1.26", mod, version)
		}
	}
	if got := strings.Split(read(t, "go.mod"), "\n")[0]; got != "module "+modulePath {
		t.Errorf("go.mod: %q", got)
	}
}

// TestRootLayout: w katalogu głównym leżą najwyżej cztery pliki rodziny go*go; pliki ukryte się nie liczą.
// REQ: API-004
func TestRootLayout(t *testing.T) {
	allowed := map[string]bool{"LICENSE": true, "NOTICE": true, "README.md": true, "go.mod": true}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !allowed[e.Name()] {
			t.Errorf("unexpected file in the repository root: %s", e.Name())
		}
		delete(allowed, e.Name())
	}
	for name := range allowed {
		t.Errorf("missing file in the repository root: %s", name)
	}
}
