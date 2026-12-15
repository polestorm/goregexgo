package exec

import (
	"fmt"
	"unicode/utf8"

	"github.com/polestorm/goregexgo/internal/prog"
)

// Ten plik to szukanie z pozycjami dla programu jednoznacznego (prog.Single): próba od jednej pozycji startu ma
// jeden wątek. Starty próbujemy po kolei, więc wygrywa najwcześniejszy, jak w torze z listami wątków.
//
// Próba bez powodzenia czyta znaki, które następna może czytać jeszcze raz. Żeby czas został liniowy, praca
// nieudanych prób jednego wywołania jest ograniczona (failedPerByte na bajt już przejrzany i failedBase); po
// przekroczeniu resztę napisu przejmuje tor z listami wątków, który prowadzi wszystkie starty naraz.
const (
	failedPerByte = 2
	failedBase    = 64
)

// runSingle szuka od pozycji from. rest mniejsze od zera oznacza, że odpowiedź jest gotowa; w przeciwnym razie
// to pozycja, od której ma szukać tor z listami wątków. Krok to jeden przeczytany znak albo przeskoczony bajt.
func (m *Machine) runSingle(t *prog.Single, s string, from int) (caps []int, ok bool, rest int, err *Error) {
	next, cl, last := t.Next, t.Classes, int32(t.Width-1)
	ncap := m.ncap
	for len(m.ccaps) < ncap {
		m.ccaps = append(m.ccaps, 0)
	}
	cur := m.ccaps[:ncap]
	steps, failed := m.steps, 0
	limit := m.stepLimit
	if limit <= 0 {
		limit = 1<<63 - 1
	}
	over := func() ([]int, bool, int, *Error) {
		m.steps = limit + 1
		return nil, false, -1, &Error{CodeBudget, fmt.Sprintf("matching took more than %d steps", m.stepLimit)}
	}
	for start := from; ; {
		to := m.p.First.Skip(s, start)
		if steps += int64(to - start); steps > limit {
			return over()
		}
		if start = to; start >= len(s) {
			m.steps = steps
			return nil, false, -1, nil
		}
		for i := range cur {
			cur[i] = -1
		}
		// Ostatnie dopasowanie próby: pozycja i stan. Pozycje grup przepisujemy do matched dopiero, gdy
		// następne przejście ma je zmienić (pending).
		end, endState, pending := -1, int32(0), false
		st, pos := int32(0), start
		for {
			if next[st+last] >= 0 {
				end, endState, pending = pos, st, true
			}
			if pos >= len(s) {
				break
			}
			if steps++; steps > limit {
				return over()
			}
			var class, width int
			if c := s[pos]; c < utf8.RuneSelf {
				class, width = cl.ASCII(c), 1
			} else {
				var r rune
				r, width = utf8.DecodeRuneInString(s[pos:])
				class = cl.Of(r)
			}
			to := next[int(st)+class]
			if to < 0 {
				if to == prog.SingleDead {
					break
				}
				if pending {
					m.matched = append(m.matched[:0], cur...)
					pending = false
				}
				edge := &t.Edges[prog.SingleDead-1-to]
				for _, slot := range edge.Saves {
					if int(slot) < ncap {
						cur[slot] = pos
					}
				}
				to = edge.To
			}
			st = to
			pos += width
		}
		if end >= 0 {
			if pending {
				m.matched = append(m.matched[:0], cur...)
			}
			for _, slot := range t.Finals[next[endState+last]] {
				if int(slot) < ncap {
					m.matched[slot] = end
				}
			}
			m.matched[0], m.matched[1] = start, end
			m.steps = steps
			return m.matched, true, -1, nil
		}
		failed += pos - start
		_, width := utf8.DecodeRuneInString(s[start:])
		start += width
		if failed > failedPerByte*(start-from)+failedBase {
			m.steps = steps
			return nil, false, start, nil
		}
	}
}

// singleTable podaje tablicę programu jednoznacznego, gdy to wywołanie może jej użyć. Dopasowanie całego napisu
// wybiera inną ścieżkę (dopasowanie w środku się nie liczy), więc zostaje w torze z listami wątków.
func (m *Machine) singleTable(full bool) *prog.Single {
	if full || m.noSingle {
		return nil
	}
	return m.p.Single()
}
