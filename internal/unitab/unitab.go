// Package unitab jest jedynym miejscem, z którego silnik bierze dane o znakach: kategorie ogólne Unicode,
// bloki, warianty wielkości liter i znaki nazw XML. Kategorie i warianty wielkości liter pochodzą dziś z pakietu
// unicode biblioteki standardowej Go, więc zależą od wersji Go (ADR 0001, pkt 10); bloki i znaki nazw to własne
// tablice generowane narzędziem tools/gentables. Przejście na własne tablice Unicode zmieni tylko ten pakiet.
//
// Zbiory są liczone raz i dzielone: wywołujący ich nie zmienia.
package unitab

import (
	"sort"
	"sync"
	"unicode"

	"github.com/polestorm/goregexgo/internal/charset"
)

// Version to wersja Unicode, z której pochodzą kategorie i warianty wielkości liter.
const Version = unicode.Version

// XMLChars to znaki XML 1.0: #x9 | #xA | #xD | [#x20-#xD7FF] | [#xE000-#xFFFD] | [#x10000-#x10FFFF].
// Dopełnienie klasy znaków w XSD i XPath liczy się względem tego zbioru (XML Schema Part 2, F.1).
var XMLChars = charset.Set{{Lo: 0x9, Hi: 0xA}, {Lo: 0xD, Hi: 0xD}, {Lo: 0x20, Hi: 0xD7FF}, {Lo: 0xE000, Hi: 0xFFFD}, {Lo: 0x10000, Hi: 0x10FFFF}}

func fromRanges(rs [][2]rune) charset.Set {
	s := make(charset.Set, len(rs))
	for i, r := range rs {
		s[i] = charset.Range{Lo: r[0], Hi: r[1]}
	}
	return s.Normalize()
}

// fromTable zamienia tablicę Unicode z biblioteki standardowej na zbiór.
func fromTable(t *unicode.RangeTable) charset.Set {
	var s charset.Set
	for _, r := range t.R16 {
		if r.Stride == 1 {
			s = append(s, charset.Range{Lo: rune(r.Lo), Hi: rune(r.Hi)})
			continue
		}
		for c := rune(r.Lo); c <= rune(r.Hi); c += rune(r.Stride) {
			s = append(s, charset.Range{Lo: c, Hi: c})
		}
	}
	for _, r := range t.R32 {
		if r.Stride == 1 {
			s = append(s, charset.Range{Lo: rune(r.Lo), Hi: rune(r.Hi)})
			continue
		}
		for c := rune(r.Lo); c <= rune(r.Hi); c += rune(r.Stride) {
			s = append(s, charset.Range{Lo: c, Hi: c})
		}
	}
	return s.Normalize()
}

// categoryNames to wartości IsCategory z XML Schema Part 2, dodatek F (produkcje [28]–[35]). Kategorii Cs
// (surogaty) tam nie ma.
var categoryNames = []string{
	"L", "Lu", "Ll", "Lt", "Lm", "Lo",
	"M", "Mn", "Mc", "Me",
	"N", "Nd", "Nl", "No",
	"P", "Pc", "Pd", "Ps", "Pe", "Pi", "Pf", "Po",
	"Z", "Zs", "Zl", "Zp",
	"S", "Sm", "Sc", "Sk", "So",
	"C", "Cc", "Cf", "Co", "Cn",
}

var (
	categoryOnce sync.Once
	categories   map[string]charset.Set
)

// Category zwraca znaki XML należące do kategorii ogólnej Unicode o nazwie z dodatku F. „Cn” (znaki
// nieprzypisane) i „C” liczymy sami: Cn to dopełnienie sumy pozostałych kategorii dwuliterowych, a C nie
// obejmuje surogatów.
func Category(name string) (charset.Set, bool) {
	categoryOnce.Do(func() {
		categories = map[string]charset.Set{}
		var assigned charset.Set
		for n, t := range unicode.Categories {
			if len(n) == 2 && n != "Cn" {
				assigned = assigned.Union(fromTable(t))
			}
		}
		cn := assigned.Invert().Intersect(XMLChars)
		for _, n := range categoryNames {
			switch n {
			case "Cn":
				categories[n] = cn
			case "C":
				categories[n] = fromTable(unicode.Cc).Union(fromTable(unicode.Cf)).Union(fromTable(unicode.Co)).Intersect(XMLChars).Union(cn)
			default:
				categories[n] = fromTable(unicode.Categories[n]).Intersect(XMLChars)
			}
		}
	})
	s, ok := categories[name]
	return s, ok
}

var (
	blockOnce          sync.Once
	blockSets, block31 map[string]charset.Set
)

func blockTables() {
	blockOnce.Do(func() {
		blockSets, block31 = map[string]charset.Set{}, map[string]charset.Set{}
		for name, rs := range blocks {
			blockSets[name] = fromRanges(rs).Intersect(XMLChars)
		}
		for name, rs := range blocks31 {
			block31[name] = fromRanges(rs).Intersect(XMLChars)
		}
	})
}

// Block zwraca znaki XML bloku Unicode o nazwie bez białych znaków, według wersji BlocksVersion oraz nazw
// z Unicode 3.1, których nowsze wersje nie mają. Bloki surogatów są puste.
func Block(name string) (charset.Set, bool) {
	blockTables()
	s, ok := blockSets[name]
	return s, ok
}

// Block31 zwraca blok według Unicode 3.1, czyli tablicy z XML Schema Part 2, dodatek F.1.1 (XSD 1.0). Tablica
// nie zawiera bloków surogatów.
func Block31(name string) (charset.Set, bool) {
	blockTables()
	s, ok := block31[name]
	return s, ok
}

// nameStart5 i nameCharExtra5 to produkcje [4] NameStartChar i [4a] NameChar (część dodana do [4]) z XML 1.0
// Fifth Edition. Przeniesione z goxmlgo (xmlchars); patrz docs/provenance.md.
var (
	nameStart5 = [][2]rune{
		{':', ':'}, {'A', 'Z'}, {'_', '_'}, {'a', 'z'},
		{0xC0, 0xD6}, {0xD8, 0xF6}, {0xF8, 0x2FF}, {0x370, 0x37D}, {0x37F, 0x1FFF}, {0x200C, 0x200D},
		{0x2070, 0x218F}, {0x2C00, 0x2FEF}, {0x3001, 0xD7FF}, {0xF900, 0xFDCF}, {0xFDF0, 0xFFFD}, {0x10000, 0xEFFFF},
	}
	nameCharExtra5 = [][2]rune{
		{'-', '.'}, {'0', '9'}, {0xB7, 0xB7}, {0x300, 0x36F}, {0x203F, 0x2040},
	}
)

var (
	nameOnce   sync.Once
	nameStarts [2]charset.Set
	nameChars  [2]charset.Set
)

// NameChars zwraca zbiory \i (pierwszy znak nazwy) i \c (znak nazwy) według XML 1.0: Fifth Edition, gdy fifth,
// inaczej Second Edition (to wydanie wskazuje XSD 1.0 w dodatku F).
func NameChars(fifth bool) (start, char charset.Set) {
	nameOnce.Do(func() {
		nameStarts[0], nameChars[0] = fromRanges(nameStart2), fromRanges(nameChar2)
		nameStarts[1] = fromRanges(nameStart5)
		nameChars[1] = nameStarts[1].Union(fromRanges(nameCharExtra5))
	})
	if fifth {
		return nameStarts[1], nameChars[1]
	}
	return nameStarts[0], nameChars[0]
}

// Fold zwraca znak c razem z jego wariantami wielkości liter: znakami z tej samej orbity prostego zwijania
// wielkości liter (unicode.SimpleFold).
func Fold(c rune) charset.Set {
	s := charset.Set{{Lo: c, Hi: c}}
	for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
		s = append(s, charset.Range{Lo: f, Hi: f})
	}
	return s.Normalize()
}

var (
	foldOnce sync.Once
	foldable []rune // rosnąco: znaki, które mają inny wariant wielkości liter
)

// FoldClosure dodaje do zbioru warianty wielkości liter jego znaków (F&O 3.1, 5.6.2, flaga i).
func FoldClosure(s charset.Set) charset.Set {
	foldOnce.Do(func() {
		for c := rune(0); c <= unicode.MaxRune; c++ {
			if unicode.SimpleFold(c) != c {
				foldable = append(foldable, c)
			}
		}
	})
	out := append(charset.Set(nil), s...)
	for _, r := range s {
		i := sort.Search(len(foldable), func(i int) bool { return foldable[i] >= r.Lo })
		for ; i < len(foldable) && foldable[i] <= r.Hi; i++ {
			c := foldable[i]
			for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
				out = append(out, charset.Range{Lo: f, Hi: f})
			}
		}
	}
	return out.Normalize()
}

// EqualFold mówi, czy a i b są tym samym znakiem albo wariantami wielkości liter tego samego znaku.
func EqualFold(a, b rune) bool {
	if a == b {
		return true
	}
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}
