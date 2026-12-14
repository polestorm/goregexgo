package unitab

import (
	"testing"
	"unicode"

	"github.com/polestorm/goregexgo/internal/charset"
)

// Tablica bloków jest z tej samej wersji Unicode co pakiet unicode z Go; po zmianie wersji Go trzeba ją
// wygenerować ponownie (tools/gentables).
// REQ: DET-002
func TestVersions(t *testing.T) {
	if BlocksVersion != unicode.Version || Version != unicode.Version {
		t.Fatalf("the block table is of Unicode %s, Go has %s: run tools/gentables", BlocksVersion, unicode.Version)
	}
}

func TestCategories(t *testing.T) {
	for name, tt := range map[string]struct{ in, out []rune }{
		"Lu": {[]rune{'A', 'Ż'}, []rune{'a', '1'}},
		"L":  {[]rune{'A', 'a', 'ж'}, []rune{'1', ' '}},
		"Nd": {[]rune{'0', '٣'}, []rune{'a', 'Ⅷ'}},
		"Zs": {[]rune{' ', 0xA0}, []rune{'\t'}},
		"Cc": {[]rune{'\t', '\n'}, []rune{' ', 0x1}}, // #x1 jest znakiem sterującym, ale nie znakiem XML
		"Cn": {[]rune{0x378, 0xE0080}, []rune{'a', 0xE000}},
		"C":  {[]rune{'\t', 0x378, 0xE000, 0xAD}, []rune{'a', 0xD800}},
		"Co": {[]rune{0xE000, 0x100000}, []rune{'a'}},
	} {
		set, ok := Category(name)
		if !ok || !set.IsNormal() {
			t.Fatalf("%s: %v", name, ok)
		}
		for _, c := range tt.in {
			if !set.Contains(c) {
				t.Errorf("%s lacks %U", name, c)
			}
		}
		for _, c := range tt.out {
			if set.Contains(c) {
				t.Errorf("%s contains %U", name, c)
			}
		}
	}
	for _, name := range []string{"Cs", "Xx", "", "l", "LC"} {
		if _, ok := Category(name); ok {
			t.Errorf("category %q accepted", name)
		}
	}
	// Kategorie dwuliterowe są rozłączne i razem dają wszystkie znaki XML.
	var all charset.Set
	total := 0
	for _, name := range categoryNames {
		if len(name) != 2 {
			continue
		}
		set, _ := Category(name)
		for _, r := range set {
			total += int(r.Hi-r.Lo) + 1
		}
		all = all.Union(set)
	}
	want := 0
	for _, r := range XMLChars {
		want += int(r.Hi-r.Lo) + 1
	}
	if total != want || len(all.Subtract(XMLChars)) != 0 || len(XMLChars.Subtract(all)) != 0 {
		t.Errorf("two-letter categories cover %d characters, XML has %d", total, want)
	}
}

func TestBlocks(t *testing.T) {
	if s, ok := Block("Greek"); !ok || !s.Contains('α') {
		t.Error("Greek (a name of Unicode 3.1)")
	}
	if s, ok := Block("GreekandCoptic"); !ok || !s.Contains('α') {
		t.Error("GreekandCoptic")
	}
	if s, ok := Block("HighSurrogates"); !ok || len(s) != 0 {
		t.Error("surrogate blocks are known and empty")
	}
	if _, ok := Block("NoSuchBlock"); ok {
		t.Error("unknown block accepted")
	}
	if s, ok := Block31("BasicLatin"); !ok || !s.Contains('a') || s.Contains(0x1) {
		t.Error("BasicLatin of Unicode 3.1 holds the XML characters below #x80")
	}
	if _, ok := Block31("GreekandCoptic"); ok {
		t.Error("a block name younger than Unicode 3.1 in the XSD 1.0 table")
	}
	if _, ok := Block31("HighSurrogates"); ok {
		t.Error("surrogate blocks are not in the XSD 1.0 table")
	}
	if s, _ := Block31("PrivateUse"); s.Contains(0xF0000) || !s.Contains(0xE000) {
		t.Error("PrivateUse of XSD 1.0 is the BMP area only")
	}
}

func TestNameChars(t *testing.T) {
	start2, char2 := NameChars(false)
	start5, char5 := NameChars(true)
	for _, c := range []rune{'a', 'Z', '_', ':'} {
		if !start2.Contains(c) || !start5.Contains(c) || !char2.Contains(c) || !char5.Contains(c) {
			t.Errorf("%q", c)
		}
	}
	for _, c := range []rune{'-', '.', '7', 0xB7} {
		if start2.Contains(c) || start5.Contains(c) || !char2.Contains(c) || !char5.Contains(c) {
			t.Errorf("%q", c)
		}
	}
	// Znaki, które przyjmuje dopiero Fifth Edition.
	if start2.Contains(0x10000) || !start5.Contains(0x10000) || char2.Contains(0x10000) || !char5.Contains(0x10000) {
		t.Error("editions do not differ where they should")
	}
}

func TestFold(t *testing.T) {
	if got := Fold('k'); !got.Contains('K') || !got.Contains(0x212A) || !got.Contains('k') {
		t.Errorf("Fold(k) = %v", got)
	}
	if got := Fold('1'); len(got) != 1 {
		t.Errorf("Fold(1) = %v", got)
	}
	// F&O 5.6.2: [A-Z] z flagą i pasuje także do a-z i do U+212A (KELVIN SIGN).
	got := FoldClosure(charset.Set{{Lo: 'A', Hi: 'Z'}})
	for _, c := range []rune{'a', 'z', 'Q', 0x212A, 0x17F} {
		if !got.Contains(c) {
			t.Errorf("closure of A-Z lacks %U", c)
		}
	}
	if got.Contains('1') || !got.IsNormal() {
		t.Errorf("closure of A-Z: %v", got)
	}
	if !EqualFold('k', 0x212A) || !EqualFold('a', 'a') || EqualFold('a', 'b') || !EqualFold('Σ', 'ς') {
		t.Error("EqualFold")
	}
}
