package prog

import (
	"strings"
	"unicode/utf8"
)

// First opisuje, od czego może zaczynać się dopasowanie programu: szukanie przeskakuje pozycje, na których
// dopasowanie zacząć się nie może. Program, który pasuje do napisu pustego (albo mógłby dzięki kotwicy), nie
// ma tego opisu.
type First struct {
	// Prefix to ciąg znaków, od którego zaczyna się każde dopasowanie, albo napis pusty.
	Prefix string
	ascii  [2]uint64 // znaki poniżej 128, od których dopasowanie może się zacząć
	other  bool      // dopasowanie może się zacząć od znaku od 128 wzwyż
}

// Skip podaje pierwszą pozycję od pos, na której dopasowanie może się zacząć, albo len(s).
func (f *First) Skip(s string, pos int) int {
	if f.Prefix != "" {
		i := strings.Index(s[pos:], f.Prefix)
		if i < 0 {
			return len(s)
		}
		return pos + i
	}
	for ; pos < len(s); pos++ {
		c := s[pos]
		if c >= utf8.RuneSelf {
			if f.other {
				break
			}
			continue
		}
		if f.ascii[c>>6]&(1<<(c&63)) != 0 {
			break
		}
	}
	return pos
}

// first liczy opis początku dopasowania; nil, gdy program może dopasować napis pusty.
func first(p *Prog) *First {
	f := &First{}
	seen := make([]bool, len(p.Insts))
	stack := []int32{p.Start}
	for len(stack) > 0 {
		pc := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[pc] {
			continue
		}
		seen[pc] = true
		in := &p.Insts[pc]
		switch in.Op {
		case InstChar:
			set := in.Chars.Set
			f.ascii[0] |= in.Chars.ASCII[0]
			f.ascii[1] |= in.Chars.ASCII[1]
			if n := len(set); n > 0 && set[n-1].Hi >= utf8.RuneSelf {
				f.other = true
			}
		case InstMatch, InstBackref:
			return nil
		case InstSplit, InstCntLoop:
			stack = append(stack, in.Out, in.Arg)
		default: // kotwice liczymy tak, jakby były spełnione
			stack = append(stack, in.Out)
		}
	}
	// Wspólny początek: łańcuch instrukcji jednego znaku od startu.
	var b strings.Builder
	for pc := p.Start; ; {
		in := &p.Insts[pc]
		if in.Op == InstJmp || in.Op == InstSave {
			pc = in.Out
			continue
		}
		if in.Op != InstChar || b.Len() >= 64 {
			break
		}
		r, ok := onlyRune(in.Chars.Set)
		if !ok {
			break
		}
		b.WriteRune(r)
		pc = in.Out
	}
	f.Prefix = b.String()
	return f
}
