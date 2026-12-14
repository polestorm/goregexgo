// Package syntax definiuje drzewo wyrażenia regularnego, wspólne dla wszystkich odmian. Drzewo nie zna pojęć
// XSD ani XPath (ADR 0001, pkt 3): parser odmiany rozstrzyga znaczenie klas znaków, flag i kotwic i buduje
// drzewo z poniższych węzłów.
package syntax

import (
	"math"

	"github.com/polestorm/goregexgo/internal/charset"
)

// Op to rodzaj węzła.
type Op uint8

const (
	// OpEmpty pasuje do napisu pustego.
	OpEmpty Op = iota
	// OpChar pasuje do jednego znaku ze zbioru Set; zbiór pusty nie pasuje do niczego.
	OpChar
	// OpConcat dopasowuje kolejno wszystkie Sub.
	OpConcat
	// OpAlternate dopasowuje jedno z Sub; wcześniejsze ma pierwszeństwo.
	OpAlternate
	// OpRepeat powtarza Sub[0] od Min do Max razy (Max równe Unbounded: bez górnej granicy); zachłannie albo,
	// gdy Lazy, leniwie.
	OpRepeat
	// OpGroup to grupa przechwytująca numer Index (od 1) wokół Sub[0]. Grupa nieprzechwytująca nie ma węzła.
	OpGroup
	// OpBeginText pasuje na początku napisu, OpEndText na jego końcu.
	OpBeginText
	OpEndText
	// OpBeginLine pasuje na początku napisu i po każdym znaku #xA, który nie jest ostatnim znakiem napisu;
	// OpEndLine na końcu napisu i przed każdym znakiem #xA (F&O 3.1, 5.6.2, flaga m).
	OpBeginLine
	OpEndLine
	// OpBackref pasuje do tego samego ciągu znaków, który ostatnio dopasowała grupa Index; gdy Fold, bez
	// rozróżniania wielkości liter. Grupa, która nie brała udziału, daje napis pusty (F&O 3.1, 5.6.1.4).
	OpBackref
)

// Unbounded jako Max węzła OpRepeat oznacza brak górnej granicy.
const Unbounded = -1

// MaxRepeat to największa wartość licznika, jaką przyjmuje rdzeń.
const MaxRepeat = math.MaxInt32

// Node to węzeł drzewa. Pola poza Op mają znaczenie tylko dla rodzajów, które je wymieniają.
type Node struct {
	Op       Op
	Set      charset.Set
	Sub      []*Node
	Min, Max int
	Lazy     bool
	Index    int
	Fold     bool
}

// Char buduje węzeł jednego znaku ze zbioru.
func Char(set charset.Set) *Node { return &Node{Op: OpChar, Set: set} }

// Concat buduje konkatenację.
func Concat(sub ...*Node) *Node { return &Node{Op: OpConcat, Sub: sub} }

// Alternate buduje alternatywę.
func Alternate(sub ...*Node) *Node { return &Node{Op: OpAlternate, Sub: sub} }

// Repeat buduje licznik.
func Repeat(sub *Node, min, max int, lazy bool) *Node {
	return &Node{Op: OpRepeat, Sub: []*Node{sub}, Min: min, Max: max, Lazy: lazy}
}

// Group buduje grupę przechwytującą.
func Group(index int, sub *Node) *Node { return &Node{Op: OpGroup, Sub: []*Node{sub}, Index: index} }
