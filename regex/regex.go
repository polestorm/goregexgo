package regex

import (
	"sync"
	"sync/atomic"

	"github.com/polestorm/goregexgo/internal/exec"
	"github.com/polestorm/goregexgo/internal/parse"
	"github.com/polestorm/goregexgo/internal/prog"
	"github.com/polestorm/goregexgo/internal/unitab"
)

// UnicodeVersion is the version of Unicode that character categories, blocks and case variants follow.
const UnicodeVersion = unitab.Version

// Code is the fixed code of an error. Codes do not change their meaning between versions; messages may.
type Code string

const (
	// CodeSyntax: the text is not a regular expression of the chosen flavour.
	CodeSyntax Code = "syntax"
	// CodeTooLarge: the expression is longer than the limit, a quantifier exceeds 2147483647, the compiled
	// program would exceed the limit on its size, or too many large quantifiers or repetitions of parts that
	// can match the empty string are nested in each other (more than eight without back-references).
	CodeTooLarge Code = "too-large"
	// CodeTooDeep: groups are nested deeper than the limit.
	CodeTooDeep Code = "too-deep"
	// CodeBudget: matching this input needs more work than the limits allow: more states at one position, more
	// steps, or, for an expression with a back-reference, more memory for backtracking. The answer is unknown:
	// it is neither a match nor a failure to match.
	CodeBudget Code = "budget"
	// CodeInternal: a defect of the library. It should never be returned.
	CodeInternal Code = "internal"
)

// Error is the error of this package.
type Error struct {
	// Code classifies the error; callers translate or branch on it.
	Code Code
	// Offset is the byte offset in the pattern where a syntax error was found; with the flag x it counts after
	// white space has been removed. It is zero for errors that are not about a place in the pattern.
	Offset int
	// Message describes the error in English. It is not part of the contract.
	Message string
}

// Error returns the code and the message.
func (e *Error) Error() string { return "regex: " + string(e.Code) + ": " + e.Message }

// Flags are the flags of XPath and XQuery Functions and Operators 3.1, section 5.6.2.
type Flags struct {
	DotAll          bool // s: "." matches every character, including newline and carriage return
	MultiLine       bool // m: "^" and "$" match at the starts and ends of lines
	CaseInsensitive bool // i: characters, ranges and back-references match their case variants
	Extended        bool // x: white space in the pattern is ignored outside character classes
	Literal         bool // q: every character of the pattern stands for itself
}

// ParseFlags reads a string of flag letters. It reports false if the string has a character that is not a
// flag (error FORX0001 of XPath).
func ParseFlags(s string) (Flags, bool) {
	var f Flags
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 's':
			f.DotAll = true
		case 'm':
			f.MultiLine = true
		case 'i':
			f.CaseInsensitive = true
		case 'x':
			f.Extended = true
		case 'q':
			f.Literal = true
		default:
			return f, false
		}
	}
	return f, true
}

// NameChars selects the edition of XML 1.0 that defines the name characters behind \i and \c.
type NameChars uint8

const (
	// XML10Second is XML 1.0 Second Edition, the edition that XML Schema 1.0 refers to.
	XML10Second NameChars = iota
	// XML10Fifth is XML 1.0 Fifth Edition, which accepts many more characters in names.
	XML10Fifth
)

// XSDOptions are the options of [CompileXSD].
type XSDOptions struct {
	// NameChars selects the meaning of \i and \c. The zero value is XML 1.0 Second Edition.
	NameChars NameChars
}

// Limits bound the work of matching one input. A zero field means the default, a negative one no limit.
type Limits struct {
	// MaxStates bounds the number of states (a place in the expression together with the values of its
	// counters) visited at one position of the input. An expression without large counted repetitions never
	// reaches the default limit; one with them may, and matching then returns an error with [CodeBudget].
	MaxStates int
	// MaxSteps bounds the total number of steps of one call of MatchString or FindAll (for FindAll: of all its
	// matches together). For an expression without back-references the default is 67108864 steps plus 32 for
	// every byte of the input: an ordinary expression never reaches it on an input of any length, and one that
	// keeps thousands of states alive at every position stops after about two seconds. For an expression with a
	// back-reference, which is matched by backtracking, the default is 16777216 steps. A negative value removes
	// the bound; without back-references the work is then still bounded by MaxStates times the length of the
	// input, with back-references by nothing.
	MaxSteps int64
}

// Regexp is a compiled regular expression.
type Regexp struct {
	prog     *prog.Prog
	whole    bool // the XSD flavour: an expression matches the whole input
	parents  []int
	names    bool
	empty    bool
	emptyErr error
	limits   Limits
	machines *machines
}

// WithLimits returns a copy of the expression that matches under the given limits. The copy shares the
// compiled program with the original.
func (re *Regexp) WithLimits(l Limits) *Regexp {
	c := *re
	c.limits = l
	c.machines = newMachines(re.prog, l)
	return &c
}

// machines keeps the machines of an expression between calls. The first calls use a single place: an expression
// compiled for a few values then pays for one machine and not for a pool. The pool takes over for good when two
// calls meet, after singleUses calls, or after a call on a long input, so an expression in steady use does not
// share one memory cell between goroutines, and large tables can be freed by the garbage collector.
type machines struct {
	prog   *prog.Prog
	limits exec.Limits
	spare  atomic.Pointer[exec.Machine]
	uses   atomic.Int32
	pooled atomic.Bool
	pool   sync.Pool
}

const (
	singleUses  = 64
	singleInput = 1 << 12
)

func newMachines(p *prog.Prog, l Limits) *machines {
	return &machines{prog: p, limits: exec.Limits{MaxStates: l.MaxStates, MaxSteps: l.MaxSteps}}
}

func (ms *machines) get(input int) *exec.Machine {
	if ms.pooled.Load() {
		if m, ok := ms.pool.Get().(*exec.Machine); ok {
			return m
		}
	}
	return ms.getSlow(input)
}

func (ms *machines) getSlow(input int) *exec.Machine {
	m := ms.spare.Swap(nil) // once pooled, a machine left by a call that began before the switch
	if n := ms.uses.Add(1); !ms.pooled.Load() && (n >= singleUses || input > singleInput || (m == nil && n > 1)) {
		ms.pooled.Store(true)
	}
	if m == nil {
		m = exec.New(ms.prog, ms.limits)
	}
	return m
}

func (ms *machines) put(m *exec.Machine) {
	if ms.pooled.Load() {
		ms.pool.Put(m)
	} else {
		ms.spare.Store(m)
	}
}

// CompileXPath compiles a regular expression of XPath 3.1 with the given flags. \i and \c follow XML 1.0 Fifth
// Edition. An error is an *[Error].
func CompileXPath(pattern string, flags Flags) (*Regexp, error) {
	return compile(pattern, parse.Options{
		Flavor: parse.XPath, Names5: true,
		DotAll: flags.DotAll, MultiLine: flags.MultiLine, CaseInsensitive: flags.CaseInsensitive,
		Extended: flags.Extended, Literal: flags.Literal,
	})
}

// CompileXSD compiles a regular expression of XML Schema 1.0. The expression has no groups that capture and
// matches the whole input. An error is an *[Error].
func CompileXSD(pattern string, opts XSDOptions) (*Regexp, error) {
	return compile(pattern, parse.Options{Flavor: parse.XSD10, Names5: opts.NameChars == XML10Fifth})
}

func compile(pattern string, opts parse.Options) (*Regexp, error) {
	res, perr := parse.Parse(pattern, opts)
	if perr != nil {
		return nil, &Error{Code: Code(perr.Code), Offset: perr.Offset, Message: perr.Message}
	}
	p, cerr := prog.Compile(res.Tree, prog.Options{})
	if cerr != nil {
		code := Code(cerr.Code)
		if cerr.Code == prog.CodeInvalidTree {
			code = CodeInternal
		}
		return nil, &Error{Code: code, Message: cerr.Message}
	}
	re := &Regexp{prog: p, whole: opts.Flavor == parse.XSD10, parents: res.Parents, names: res.UsesNames}
	re.machines = newMachines(p, Limits{})
	if p.MinLen == 0 { // otherwise the empty string is too short
		re.empty, re.emptyErr = re.MatchString("")
	}
	return re, nil
}

func wrap(err *exec.Error) error {
	if err == nil {
		return nil
	}
	return &Error{Code: Code(err.Code), Message: err.Message}
}

// MatchString reports whether the expression matches s: some part of s for the XPath flavour, the whole of s
// for the XSD flavour. An error is an *[Error] with the code [CodeBudget].
func (re *Regexp) MatchString(s string) (bool, error) {
	ok, _, err := re.MatchStringSteps(s, 0)
	return ok, err
}

// MatchStringSteps is [Regexp.MatchString] with a budget of steps for this call, and it reports the number of
// steps the call took, also when it returns an error. A caller with a budget for a whole computation passes
// what is left of it and subtracts what was used. A maxSteps of zero means the limit of the expression
// ([Limits]), a negative one no limit. The number of steps depends only on the expression, the input and the
// version of the library, not on the machine and not on what was matched before. Steps bound the work a call
// may need; they do not measure the time it took: an answer found in tables kept from earlier calls costs the
// same steps as the first one.
func (re *Regexp) MatchStringSteps(s string, maxSteps int64) (matched bool, steps int64, err error) {
	m := re.machine(maxSteps, len(s))
	var ok bool
	var xerr *exec.Error
	if re.whole {
		_, ok, xerr = m.Full(s, -1)
	} else {
		_, ok, xerr = m.Search(s, 0, -1)
	}
	steps = m.Steps()
	re.machines.put(m)
	return ok, steps, wrap(xerr)
}

func (re *Regexp) machine(maxSteps int64, input int) *exec.Machine {
	m := re.machines.get(input)
	if maxSteps == 0 {
		maxSteps = re.limits.MaxSteps
	}
	m.SetMaxSteps(maxSteps)
	return m
}

// FindAll returns the successive non-overlapping matches in s, each as pairs of byte offsets: the start and
// the end of the whole match, then of every capturing group in order; both are -1 for a group that took no
// part in the match. A group inside a repetition reports the last iteration it took part in. An empty match
// that touches the end of the previous match is left out. For the XSD flavour the result is the whole input
// or nothing. An error is an *[Error] with the code [CodeBudget].
func (re *Regexp) FindAll(s string) ([][]int, error) {
	all, _, err := re.FindAllSteps(s, 0)
	return all, err
}

// FindAllSteps is [Regexp.FindAll] with a budget of steps for this call, for all matches together, and it
// reports the number of steps the call took; see [Regexp.MatchStringSteps].
func (re *Regexp) FindAllSteps(s string, maxSteps int64) (matches [][]int, steps int64, err error) {
	m := re.machine(maxSteps, len(s))
	defer re.machines.put(m)
	if re.whole {
		caps, ok, err := m.Full(s, re.prog.NumGroups)
		if err != nil || !ok {
			return nil, m.Steps(), wrap(err)
		}
		return [][]int{caps}, m.Steps(), nil
	}
	all, xerr := m.FindAll(s, re.prog.NumGroups)
	return all, m.Steps(), wrap(xerr)
}

// Backtracks reports whether the expression is matched by backtracking under a step budget, which is the case
// exactly when it has a back-reference. Every other expression is matched without backtracking, in time linear
// in the length of the input.
func (re *Regexp) Backtracks() bool { return re.prog.Backtrack }

// Groups returns the number of capturing groups.
func (re *Regexp) Groups() int { return re.prog.NumGroups }

// Parent returns the number of the capturing group that directly contains group n (counted from 1), or 0 if
// group n is not inside another capturing group. It panics if n is not the number of a group.
func (re *Regexp) Parent(n int) int { return re.parents[n-1] }

// MatchesEmpty reports whether the expression matches the empty string (XPath raises FORX0003 for such an
// expression in fn:replace, fn:tokenize and fn:analyze-string).
func (re *Regexp) MatchesEmpty() (bool, error) { return re.empty, re.emptyErr }

// UsesNameChars reports whether the expression uses \i, \c, \I or \C, that is, whether its meaning depends on
// the edition of XML chosen in [XSDOptions].
func (re *Regexp) UsesNameChars() bool { return re.names }
