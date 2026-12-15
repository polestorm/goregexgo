// Package parse czyta wyrażenie regularne w jednej z odmian i buduje drzewo rdzenia (internal/syntax).
//
// Odmiany:
//
//   - XSD 1.0: XML Schema Part 2: Datatypes Second Edition, dodatek F. Bez kotwic, grup przechwytujących
//     i liczników leniwych; wyrażenie dopasowuje się zawsze do całego napisu (o to dba wywołujący);
//   - XPath 3.1: XPath and XQuery Functions and Operators 3.1, rozdz. 5.6.1 i 5.6.2: składnia XSD rozszerzona
//     o kotwice ^ i $, liczniki leniwe, grupy przechwytujące i nieprzechwytujące, odwołania wsteczne oraz flagi.
//
// Klasy znaków liczymy tutaj jako zbiory przedziałów (odejmowanie klas, dopełnienia względem znaków XML,
// kategorie i bloki Unicode, warianty wielkości liter przy fladze i), więc do rdzenia trafiają gotowe zbiory.
//
// Parser przeniesiono z goxpath3go (internal/xregex) i goxsdgo (internal/regex), gdzie dawał napis w składni
// RE2; patrz docs/provenance.md.
package parse

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/charset"
	"github.com/polestorm/goregexgo/internal/syntax"
	"github.com/polestorm/goregexgo/internal/unitab"
)

// Code to stały kod błędu parsera.
type Code string

const (
	// CodeSyntax: tekst nie jest wyrażeniem regularnym wybranej odmiany.
	CodeSyntax Code = "syntax"
	// CodeTooLarge: wyrażenie jest dłuższe niż limit albo licznik przekracza największą wartość rdzenia.
	CodeTooLarge Code = "too-large"
	// CodeTooDeep: grupy są zagnieżdżone głębiej niż limit.
	CodeTooDeep Code = "too-deep"
)

// Error to błąd parsera.
type Error struct {
	Code Code
	// Offset to przesunięcie w bajtach we wzorcu; przy fladze x liczone po usunięciu białych znaków.
	Offset  int
	Message string
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// Flavor to odmiana wyrażeń.
type Flavor uint8

const (
	// XPath to odmiana XPath 3.1.
	XPath Flavor = iota
	// XSD10 to odmiana XSD 1.0.
	XSD10
)

// Wartości domyślne limitów: docs/adr/0003-limits.md.
const (
	DefaultMaxPattern = 1 << 20
	DefaultMaxNesting = 1000
)

// Options wybiera odmianę i flagi.
type Options struct {
	Flavor Flavor
	// Flagi F&O 5.6.2; tylko dla odmiany XPath.
	DotAll, MultiLine, CaseInsensitive, Extended, Literal bool
	// Names5: \i i \c według XML 1.0 Fifth Edition zamiast Second Edition.
	Names5 bool
	// MaxPattern ogranicza długość wzorca w bajtach, MaxNesting zagnieżdżenie grup. Zero: wartość domyślna,
	// wartość ujemna: bez limitu.
	MaxPattern, MaxNesting int
}

// Result to wynik parsera.
type Result struct {
	Tree *syntax.Node
	// Parents[n-1] to numer grupy przechwytującej, w której bezpośrednio leży grupa n; 0, gdy w żadnej.
	Parents []int
	// Backrefs: wyrażenie ma odwołanie wsteczne. UsesNames: wyrażenie używa \i albo \c, więc zależy od Names5.
	Backrefs, UsesNames bool
}

func limit(v, def int) int {
	switch {
	case v == 0:
		return def
	case v < 0:
		return int(^uint(0) >> 1)
	}
	return v
}

// Parse czyta wzorzec.
func Parse(pattern string, opts Options) (*Result, *Error) {
	if len(pattern) > limit(opts.MaxPattern, DefaultMaxPattern) {
		return nil, &Error{Code: CodeTooLarge, Message: fmt.Sprintf("the regular expression is longer than %d bytes", limit(opts.MaxPattern, DefaultMaxPattern))}
	}
	if !utf8.ValidString(pattern) {
		return nil, &Error{Code: CodeSyntax, Message: "the regular expression is not valid UTF-8"}
	}
	xpath := opts.Flavor == XPath
	p := &parser{src: pattern, opts: opts, xpath: xpath, fold: xpath && opts.CaseInsensitive, maxDepth: limit(opts.MaxNesting, DefaultMaxNesting)}
	if xpath && opts.Literal {
		var sub []*syntax.Node
		for _, c := range pattern {
			sub = append(sub, p.char(p.charSet(c)))
		}
		return &Result{Tree: syntax.Concat(sub...)}, nil
	}
	if xpath && opts.Extended {
		p.src = stripSpace(pattern)
	}
	tree, err := p.regExp()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		return nil, p.fail("unexpected %q", p.peek())
	}
	return &Result{Tree: tree, Parents: p.parents, Backrefs: p.backrefs, UsesNames: p.usesNames}, nil
}

// stripSpace usuwa białe znaki poza wyrażeniami klas znaków (flaga x).
func stripSpace(s string) string {
	var b strings.Builder
	depth := 0
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if depth == 0 && (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
			continue
		}
		b.WriteByte(c)
		switch {
		case escaped:
			escaped = false
		case c == '\\':
			escaped = true
		case c == '[':
			depth++
		case c == ']' && depth > 0:
			depth--
		}
	}
	return b.String()
}

type parser struct {
	src      string
	pos      int
	opts     Options
	xpath    bool
	fold     bool
	depth    int
	maxDepth int
	// closed[n-1]: grupa przechwytująca n jest już zamknięta; open: stos otwartych grup przechwytujących
	closed              []bool
	parents             []int
	open                []int
	backrefs, usesNames bool

	// Węzły, listy poddrzew i zbiory jednego znaku przydzielamy blokami: wyrażenie ma ich tyle, ile znaków.
	nodes  []syntax.Node
	lists  []*syntax.Node
	ranges []charset.Range
	stack  []*syntax.Node // poddrzewa gałęzi i alternatyw, które jeszcze czytamy
}

// block to wielkość następnego bloku: tyle, ile zostało znaków wyrażenia, w granicach od 4 do 64.
func (p *parser) block() int { return min(max(len(p.src)-p.pos+1, 4), 64) }

func (p *parser) node(n syntax.Node) *syntax.Node {
	if len(p.nodes) == cap(p.nodes) {
		p.nodes = make([]syntax.Node, 0, p.block())
	}
	p.nodes = append(p.nodes, n)
	return &p.nodes[len(p.nodes)-1]
}

// list kopiuje poddrzewa do bloku list.
func (p *parser) list(sub ...*syntax.Node) []*syntax.Node {
	if len(p.lists)+len(sub) > cap(p.lists) {
		p.lists = make([]*syntax.Node, 0, max(len(sub), p.block()))
	}
	at := len(p.lists)
	p.lists = append(p.lists, sub...)
	return p.lists[at:len(p.lists):len(p.lists)]
}

func (p *parser) char(set charset.Set) *syntax.Node {
	return p.node(syntax.Node{Op: syntax.OpChar, Set: set})
}

func (p *parser) fail(format string, args ...any) *Error {
	return &Error{Code: CodeSyntax, Offset: p.pos, Message: fmt.Sprintf(format, args...)}
}

func (p *parser) eof() bool { return p.pos >= len(p.src) }

func (p *parser) peek() rune {
	c, _ := p.decode(p.pos)
	return c
}

func (p *parser) peekAt(n int) rune {
	pos := p.pos
	for ; n > 0 && pos < len(p.src); n-- {
		_, w := p.decode(pos)
		pos += w
	}
	c, _ := p.decode(pos)
	return c
}

func (p *parser) next() rune {
	c, w := p.decode(p.pos)
	p.pos += w
	return c
}

// decode czyta znak na pozycji pos; zwraca -1 na końcu.
func (p *parser) decode(pos int) (rune, int) {
	if pos >= len(p.src) {
		return -1, 0
	}
	return utf8.DecodeRuneInString(p.src[pos:])
}

// charSet to zbiór jednego znaku, przy fladze i z jego wariantami wielkości liter.
func (p *parser) charSet(c rune) charset.Set {
	if p.fold {
		return unitab.Fold(c)
	}
	if len(p.ranges) == cap(p.ranges) {
		p.ranges = make([]charset.Range, 0, p.block())
	}
	at := len(p.ranges)
	p.ranges = append(p.ranges, charset.Range{Lo: c, Hi: c})
	return charset.Set(p.ranges[at : at+1 : at+1])
}

// dot to zbiór kropki bez flagi s.
var dot = sync.OnceValue(func() charset.Set { return complement(charset.Of('\n', '\r')) })

func complement(s charset.Set) charset.Set { return s.Invert().Intersect(unitab.XMLChars) }

// regExp ::= branch ( '|' branch )*
func (p *parser) regExp() (*syntax.Node, *Error) {
	first, err := p.branch()
	if err != nil {
		return nil, err
	}
	if p.eof() || p.peek() != '|' {
		return first, nil
	}
	base := len(p.stack)
	p.stack = append(p.stack, first)
	for !p.eof() && p.peek() == '|' {
		p.next()
		b, err := p.branch()
		if err != nil {
			return nil, err
		}
		p.stack = append(p.stack, b)
	}
	n := p.node(syntax.Node{Op: syntax.OpAlternate, Sub: p.list(p.stack[base:]...)})
	p.stack = p.stack[:base]
	return n, nil
}

// branch ::= piece*
func (p *parser) branch() (*syntax.Node, *Error) {
	base := len(p.stack)
	for !p.eof() {
		c := p.peek()
		if c == '|' || c == ')' {
			break
		}
		piece, err := p.piece()
		if err != nil {
			return nil, err
		}
		p.stack = append(p.stack, piece)
	}
	pieces := p.stack[base:]
	p.stack = p.stack[:base]
	switch len(pieces) {
	case 0:
		return p.node(syntax.Node{Op: syntax.OpEmpty}), nil
	case 1:
		return pieces[0], nil
	}
	return p.node(syntax.Node{Op: syntax.OpConcat, Sub: p.list(pieces...)}), nil
}

// piece ::= atom quantifier?; quantifier ::= ( [?*+] | '{' quantity '}' ) '?'?
// Znak '?' po liczniku (licznik leniwy) należy tylko do odmiany XPath.
func (p *parser) piece() (*syntax.Node, *Error) {
	atom, err := p.atom()
	if err != nil {
		return nil, err
	}
	if p.eof() {
		return atom, nil
	}
	min, max := 0, 0
	switch p.peek() {
	case '?':
		p.next()
		min, max = 0, 1
	case '*':
		p.next()
		min, max = 0, syntax.Unbounded
	case '+':
		p.next()
		min, max = 1, syntax.Unbounded
	case '{':
		if min, max, err = p.quantity(); err != nil {
			return nil, err
		}
	default:
		return atom, nil
	}
	lazy := false
	if p.xpath && !p.eof() && p.peek() == '?' {
		p.next()
		lazy = true
	}
	return p.node(syntax.Node{Op: syntax.OpRepeat, Sub: p.list(atom), Min: min, Max: max, Lazy: lazy}), nil
}

// quantity czyta '{' quantity '}': {n}, {n,} albo {n,m} z n <= m.
func (p *parser) quantity() (int, int, *Error) {
	p.next() // '{'
	num := func() (int, *Error) {
		start := p.pos
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
			p.next()
		}
		if start == p.pos {
			return 0, p.fail("a quantifier needs a number")
		}
		v, err := strconv.Atoi(p.src[start:p.pos])
		if err != nil || v > syntax.MaxRepeat {
			return 0, &Error{Code: CodeTooLarge, Offset: start, Message: fmt.Sprintf("a quantifier is larger than %d", syntax.MaxRepeat)}
		}
		return v, nil
	}
	n, err := num()
	if err != nil {
		return 0, 0, err
	}
	m := n
	if !p.eof() && p.peek() == ',' {
		p.next()
		if !p.eof() && p.peek() == '}' {
			m = syntax.Unbounded
		} else if m, err = num(); err != nil {
			return 0, 0, err
		}
	}
	if p.eof() || p.next() != '}' {
		return 0, 0, p.fail("a quantifier is not closed")
	}
	if m != syntax.Unbounded && m < n {
		return 0, 0, p.fail("the quantifier {%d,%d} has its maximum below its minimum", n, m)
	}
	return n, m, nil
}

// atom ::= Char | charClass | '(' regExp ')', w odmianie XPath także '(?:' regExp ')' i backReference.
func (p *parser) atom() (*syntax.Node, *Error) {
	c := p.peek()
	switch c {
	case '(':
		return p.group()
	case '[':
		p.next()
		set, err := p.charClassExpr()
		if err != nil {
			return nil, err
		}
		return p.char(set), nil
	case '.':
		p.next()
		if p.xpath && p.opts.DotAll {
			return p.char(unitab.XMLChars), nil
		}
		return p.char(dot()), nil
	case '^', '$':
		if !p.xpath {
			break // w XSD to zwykłe znaki
		}
		p.next()
		op := syntax.OpBeginText
		switch {
		case c == '^' && p.opts.MultiLine:
			op = syntax.OpBeginLine
		case c == '$' && p.opts.MultiLine:
			op = syntax.OpEndLine
		case c == '$':
			op = syntax.OpEndText
		}
		return p.node(syntax.Node{Op: op}), nil
	case '\\':
		if d := p.peekAt(1); p.xpath && d >= '1' && d <= '9' {
			return p.backReference()
		}
		set, single, err := p.escape()
		if err != nil {
			return nil, err
		}
		if single >= 0 {
			set = p.charSet(single)
		}
		return p.char(set), nil
	case '?', '*', '+', ')', '{', '}', ']', '|':
		return nil, p.fail("unexpected %q", c)
	}
	p.next()
	if !unitab.XMLChars.Contains(c) {
		p.pos -= utf8.RuneLen(c)
		return nil, p.fail("the character %U is not an XML character", c)
	}
	return p.char(p.charSet(c)), nil
}

func (p *parser) group() (*syntax.Node, *Error) {
	p.next() // '('
	p.depth++
	if p.depth > p.maxDepth {
		return nil, &Error{Code: CodeTooDeep, Offset: p.pos, Message: fmt.Sprintf("the groups of the regular expression are nested more than %d levels deep", p.maxDepth)}
	}
	number := 0
	if p.xpath {
		if strings.HasPrefix(p.src[p.pos:], "?:") {
			p.pos += 2
		} else {
			if p.peek() == '?' {
				return nil, p.fail("unexpected ? after (")
			}
			number = len(p.parents) + 1
			parent := 0
			if len(p.open) > 0 {
				parent = p.open[len(p.open)-1]
			}
			p.closed = append(p.closed, false)
			p.parents = append(p.parents, parent)
			p.open = append(p.open, number)
		}
	}
	sub, err := p.regExp()
	if err != nil {
		return nil, err
	}
	if p.eof() || p.next() != ')' {
		return nil, p.fail("a group is not closed")
	}
	p.depth--
	if number == 0 {
		return sub, nil
	}
	p.closed[number-1] = true
	p.open = p.open[:len(p.open)-1]
	return p.node(syntax.Node{Op: syntax.OpGroup, Sub: p.list(sub), Index: number}), nil
}

// backReference czyta \N i sprawdza je (F&O 5.6.1.4).
func (p *parser) backReference() (*syntax.Node, *Error) {
	start := p.pos
	p.next() // '\'
	n := int(p.next() - '0')
	groups := len(p.parents)
	// dalsze cyfry należą do odwołania, dopóki grupa o takim numerze już istnieje
	for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
		if m := n*10 + int(p.peek()-'0'); m <= groups {
			n = m
			p.next()
			continue
		}
		break
	}
	if n > groups || !p.closed[n-1] {
		p.pos = start
		return nil, p.fail("the back-reference \\%d refers to a group that is not there or not closed yet", n)
	}
	p.backrefs = true
	return &syntax.Node{Op: syntax.OpBackref, Index: n, Fold: p.fold}, nil
}

var spaceSet = charset.Set{{Lo: '\t', Hi: '\n'}, {Lo: '\r', Hi: '\r'}, {Lo: ' ', Hi: ' '}}

func category(name string) charset.Set {
	s, _ := unitab.Category(name)
	return s
}

// wordSet to \w ≡ [#x0000-#x10FFFF]-[\p{P}\p{Z}\p{C}].
func wordSet() charset.Set {
	return unitab.XMLChars.Subtract(category("P").Union(category("Z")).Union(category("C")))
}

// property zwraca zbiór dla \p{name}: kategorię ogólną albo blok (IsX).
func (p *parser) property(name string) (charset.Set, bool) {
	if set, ok := unitab.Category(name); ok {
		return set, true
	}
	block, ok := strings.CutPrefix(name, "Is")
	if !ok {
		return nil, false
	}
	if p.xpath {
		// bloki surogatów są puste, bo ich znaki nie występują w napisach XPath
		return unitab.Block(block)
	}
	switch block {
	case "HighSurrogates", "LowSurrogates", "HighPrivateUseSurrogates":
		// F.1 wyłącza bloki surogatów, bo ich znaki nie występują w dokumentach XML. Zestaw W3C (MS-Regex
		// reN75) oczekuje jednak poprawnego schematu: nazwę przyjmujemy, a zbiór jest pusty (goxsdgo, ADR 0005).
		return nil, true
	}
	return unitab.Block31(block)
}

// escape czyta charClassEsc po '\'. Dla pojedynczego znaku (SingleCharEsc) zwraca go w single, dla klas
// zwraca zbiór i single == -1.
func (p *parser) escape() (charset.Set, rune, *Error) {
	p.next() // '\'
	if p.eof() {
		return nil, 0, p.fail("a backslash ends the regular expression")
	}
	start := p.pos
	c := p.next()
	names := func() (charset.Set, charset.Set) {
		p.usesNames = true
		return unitab.NameChars(p.opts.Names5)
	}
	switch c {
	case 'n':
		return nil, '\n', nil
	case 'r':
		return nil, '\r', nil
	case 't':
		return nil, '\t', nil
	case '\\', '|', '.', '?', '*', '+', '(', ')', '{', '}', '-', '[', ']', '^':
		return nil, c, nil
	case '$':
		if p.xpath { // F&O 5.6.1.1 dodaje $ do SingleCharEsc
			return nil, c, nil
		}
	case 's':
		return spaceSet, -1, nil
	case 'S':
		return complement(spaceSet), -1, nil
	case 'i':
		start, _ := names()
		return start, -1, nil
	case 'I':
		start, _ := names()
		return complement(start), -1, nil
	case 'c':
		_, char := names()
		return char, -1, nil
	case 'C':
		_, char := names()
		return complement(char), -1, nil
	case 'd':
		return category("Nd"), -1, nil
	case 'D':
		return complement(category("Nd")), -1, nil
	case 'w':
		return wordSet(), -1, nil
	case 'W':
		return complement(wordSet()), -1, nil
	case 'p', 'P':
		if p.eof() || p.next() != '{' {
			return nil, 0, p.fail(`\%c needs {`, c)
		}
		end := strings.IndexByte(p.src[p.pos:], '}')
		if end < 0 {
			return nil, 0, p.fail(`\%c{ is not closed`, c)
		}
		name := p.src[p.pos : p.pos+end]
		set, ok := p.property(name)
		if !ok {
			return nil, 0, p.fail("unknown character property %q", name)
		}
		p.pos += end + 1
		if c == 'P' {
			set = complement(set)
		}
		return set, -1, nil
	}
	p.pos = start
	return nil, 0, p.fail("unknown escape \\%c", c)
}

// charClassExpr ::= '[' charGroup ']'; '[' już przeczytany.
// charGroup ::= posCharGroup | negCharGroup | charClassSub
//
// Przy fladze i warianty wielkości liter dostają znaki i przedziały (chars), a klasy z ucieczek nie (F&O 5.6.2).
func (p *parser) charClassExpr() (charset.Set, *Error) {
	negative := false
	if p.peek() == '^' {
		p.next()
		negative = true
	}
	var chars, classes charset.Set
	finish := func() charset.Set {
		chars = chars.Normalize().Intersect(unitab.XMLChars)
		if p.fold {
			chars = unitab.FoldClosure(chars)
		}
		set := chars.Union(classes)
		if negative {
			set = complement(set)
		}
		return set
	}
	first := true
	for {
		if p.eof() {
			return nil, p.fail("a character class is not closed")
		}
		c := p.peek()
		if c == ']' {
			if first {
				return nil, p.fail("an empty character class")
			}
			p.next()
			break
		}
		if c == '-' {
			switch next := p.peekAt(1); {
			case next == '[' && !first:
				// charClassSub: grupa '-' charClassExpr ']'
				p.next()
				p.next()
				sub, err := p.charClassExpr()
				if err != nil {
					return nil, err
				}
				if p.eof() || p.next() != ']' {
					return nil, p.fail("a character class subtraction must end the class")
				}
				return finish().Subtract(sub), nil
			case first || next == ']' || (next == '-' && p.peekAt(2) == '['):
				// '-' jest zwykłym znakiem tylko na początku albo na końcu grupy (także tuż przed odejmowaniem:
				// [a-z--[b-z]], produkcje [14] i [16])
				p.next()
				chars = append(chars, charset.Range{Lo: '-', Hi: '-'})
				first = false
				continue
			case p.xpath:
				// '-' po przedziale albo po klasie nie może zaczynać przedziału, więc jest znakiem (tak czyta
				// to XSD 1.1, a zestaw QT3 tego oczekuje)
				p.next()
				chars = append(chars, charset.Range{Lo: '-', Hi: '-'})
				continue
			default:
				return nil, p.fail("an unescaped - inside a character class")
			}
		}
		var lo rune
		switch {
		case c == '\\':
			esc, single, err := p.escape()
			if err != nil {
				return nil, err
			}
			if single < 0 {
				classes = classes.Union(esc)
				first = false
				continue
			}
			lo = single
		case c == '[':
			return nil, p.fail("an unescaped [ inside a character class")
		default:
			p.next()
			if !unitab.XMLChars.Contains(c) {
				return nil, p.fail("the character %U is not an XML character", c)
			}
			lo = c
		}
		hi := lo
		// seRange ::= charOrEsc '-' charOrEsc, chyba że '-' kończy grupę albo zaczyna odejmowanie.
		if p.peek() == '-' && p.peekAt(1) != ']' && p.peekAt(1) != '[' && p.peekAt(1) != -1 {
			p.next()
			e := p.peek()
			switch e {
			case '\\':
				_, single, err := p.escape()
				if err != nil {
					return nil, err
				}
				if single < 0 {
					return nil, p.fail("the end of a range must be a single character")
				}
				hi = single
			default:
				p.next()
				if !unitab.XMLChars.Contains(e) {
					return nil, p.fail("the character %U is not an XML character", e)
				}
				hi = e
			}
			if hi < lo {
				return nil, p.fail("the range %q-%q is reversed", lo, hi)
			}
		}
		chars = append(chars, charset.Range{Lo: lo, Hi: hi})
		first = false
	}
	return finish(), nil
}
