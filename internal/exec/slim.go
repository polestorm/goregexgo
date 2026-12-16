package exec

import (
	"fmt"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/syntax"
)

// Ten plik to tor bez nawrotów dla programu bez liczników: ten sam algorytm co w exec.go, ale stan wątku to
// sama instrukcja, więc wątek jest mały i nie ma słownika stanów z licznikami. Tędy idzie każde wywołanie
// z pozycjami (Search, Full, FindAll) dla takiego programu.

type slim struct {
	pc  int32
	cap int32 // początek pozycji grup wątku w tablicy pozycji jego listy
}

func (m *Machine) runSlim(s string, from int, full bool) ([]int, bool, *Error) {
	p := m.p
	m.states, m.peak = 0, 0
	clist, nlist := m.sclist[:0], m.snlist[:0]
	ccaps, ncaps := m.ccaps[:0], m.ncaps[:0]
	defer func() { m.sclist, m.snlist, m.ccaps, m.ncaps = clist, nlist, ccaps, ncaps }()
	ncap := m.ncap
	matched := m.matched[:0]
	found := false
	pos := from
	m.nextPosition()
	for {
		if !found && !full && !m.anchor && len(clist) == 0 && p.First != nil {
			if to := p.First.Skip(s, pos); to > pos {
				m.steps += int64(to - pos)
				pos = to
				m.nextPosition()
			}
		}
		if !found && (!(full || m.anchor) || pos == from) {
			at := len(ccaps)
			for range ncap {
				ccaps = append(ccaps, -1)
			}
			ccaps[at] = pos
			var err *Error
			if clist, ccaps, err = m.addSlim(clist, ccaps, slim{p.Start, int32(at)}, s, pos); err != nil {
				return nil, false, err
			}
		}
		if len(clist) == 0 && (found || full || m.anchor) {
			break
		}
		c, width := rune(-1), 0
		if pos < len(s) {
			c, width = rune(s[pos]), 1
			if c >= utf8.RuneSelf {
				c, width = utf8.DecodeRuneInString(s[pos:])
			}
		}
		m.nextPosition()
		nlist, ncaps = nlist[:0], ncaps[:0]
		for i := range clist {
			t := clist[i]
			inst := &p.Insts[t.pc]
			if inst.Op == prog.InstMatch {
				if full && pos != len(s) {
					continue
				}
				found = true
				matched = append(matched[:0], ccaps[int(t.cap):int(t.cap)+ncap]...)
				matched[1] = pos
				break
			}
			if c >= 0 && inst.Matches(c) {
				at := len(ncaps)
				ncaps = append(ncaps, ccaps[int(t.cap):int(t.cap)+ncap]...)
				var err *Error
				if nlist, ncaps, err = m.addSlim(nlist, ncaps, slim{inst.Out, int32(at)}, s, pos+width); err != nil {
					return nil, false, err
				}
			}
		}
		clist, nlist = nlist, clist
		ccaps, ncaps = ncaps, ccaps
		if pos == len(s) {
			break
		}
		pos += width
	}
	m.matched = matched
	if !found {
		return nil, false, nil
	}
	return matched, true, nil
}

// addSlim: jak add, bez liczników.
func (m *Machine) addSlim(list []slim, caps []int, t slim, s string, pos int) ([]slim, []int, *Error) {
	p := m.p
	stack := append(m.sstack[:0], t)
	visits := 0
	for len(stack) > 0 {
		t := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if m.seen[t.pc] == m.gen {
			continue
		}
		m.seen[t.pc] = m.gen
		visits++
		inst := &p.Insts[t.pc]
		switch inst.Op {
		case prog.InstChar:
			if m.live == nil || m.live.alive(t.pc, pos) {
				list = append(list, t)
			}
		case prog.InstMatch:
			list = append(list, t)
		case prog.InstJmp:
			stack = append(stack, slim{inst.Out, t.cap})
		case prog.InstSplit:
			stack = append(stack, slim{inst.Arg, t.cap}, slim{inst.Out, t.cap})
		case prog.InstSave:
			if int(inst.Arg) < m.ncap {
				at := len(caps)
				caps = append(caps, caps[int(t.cap):int(t.cap)+m.ncap]...)
				caps[at+int(inst.Arg)] = pos
				t.cap = int32(at)
			}
			stack = append(stack, slim{inst.Out, t.cap})
		case prog.InstAssert:
			if holds(syntax.Op(inst.Arg), s, pos) {
				stack = append(stack, slim{inst.Out, t.cap})
			}
		}
	}
	m.sstack = stack
	m.steps += int64(visits)
	m.states += visits
	if m.maxStates > 0 && m.states > m.maxStates {
		return list, caps, &Error{CodeBudget, fmt.Sprintf("matching needs more than %d states at one position", m.maxStates)}
	}
	if m.stepLimit > 0 && m.steps > m.stepLimit {
		m.steps = m.stepLimit + 1
		return list, caps, &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
	}
	return list, caps, nil
}
