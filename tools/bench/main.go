// Command bench measures goregexgo against the regexp package of Go and other regular expression engines
// usable from Go on a fixed set of expressions and inputs. The other engines are run as they are published;
// their code is not read (docs/provenance.md).
// Every input is generated here from a fixed seed, so a run needs nothing but this repository. The method is
// described in docs/methodology.md.
//
//	go run . [-runs 5] [-filter text] [-tsv file] [-note text]
//	go run . -summary file     the ratios of a recorded result, by group
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coregx/coregex"
	"github.com/dlclark/regexp2"
	grafana "github.com/grafana/regexp"
	"github.com/polestorm/goregexgo/regex"
	re2 "github.com/wasilibs/go-re2"
)

// workload is one expression with its inputs. Both candidates run with their default limits. Pattern is written in the flavour named by Flavor; Go is the
// same expression in the syntax of the regexp package, which the other candidates accept as well (for the XSD
// flavour anchored at both ends).
type workload struct {
	Name    string
	Group   string // validate, search, findall, counters, adversarial
	Flavor  string // xsd or xpath
	Pattern string
	Flags   string
	Go      string
	Inputs  []string
	FindAll bool
	// Cold: every pass compiles the expression again and then runs it, so the measurement includes compiling
	// and the first use of the compiled expression.
	Cold bool
}

// rng is a small generator with a fixed sequence (xorshift64*), so inputs do not depend on the Go version.
type rng uint64

func (r *rng) next() uint64 {
	x := uint64(*r)
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	*r = rng(x)
	return x * 2685821657736338717
}

func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }

func (r *rng) pick(alphabet string, n int) string {
	var b strings.Builder
	for range n {
		b.WriteByte(alphabet[r.intn(len(alphabet))])
	}
	return b.String()
}

const (
	digits = "0123456789"
	lower  = "abcdefghijklmnopqrstuvwxyz"
	upper  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

var words = strings.Fields("the quick brown fox jumps over lazy dog invoice total amount date name street " +
	"city number value order item price net gross tax rate account bank transfer payment document")

// text builds n bytes of words separated by spaces and punctuation, with an occasional number and address.
func text(r *rng, n int) string {
	var b strings.Builder
	for b.Len() < n {
		switch r.intn(20) {
		case 0:
			b.WriteString(r.pick(digits, 1+r.intn(6)))
		case 1:
			b.WriteString(r.pick(lower, 3+r.intn(6)) + "@" + r.pick(lower, 3+r.intn(6)) + ".com")
		case 2:
			b.WriteString(r.pick(digits, 4) + "-" + r.pick("01", 1) + r.pick("12", 1) + "-" + r.pick("012", 1) + r.pick(digits, 1))
		default:
			b.WriteString(words[r.intn(len(words))])
		}
		if r.intn(12) == 0 {
			b.WriteString(".\n")
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

// values builds n values, about three in four produced by ok and the rest by bad.
func values(r *rng, n int, ok, bad func(*rng) string) []string {
	out := make([]string, n)
	for i := range out {
		if r.intn(4) == 0 {
			out[i] = bad(r)
		} else {
			out[i] = ok(r)
		}
	}
	return out
}

func workloads() []workload {
	r := rng(0x9e3779b97f4a7c15)
	const n = 200
	doc := text(&r, 1<<20)
	short := text(&r, 4096)
	xsd := func(name, pattern, goPattern string, in []string) workload {
		return workload{Name: name, Group: "validate", Flavor: "xsd", Pattern: pattern, Go: "^(?:" + goPattern + ")$", Inputs: in}
	}
	search := func(name, pattern, flags, goPattern string, in ...string) workload {
		return workload{Name: name, Group: "search", Flavor: "xpath", Pattern: pattern, Flags: flags, Go: goPattern, Inputs: in}
	}
	junk := func(r *rng) string { return r.pick(lower+digits+"-.", 1+r.intn(14)) }
	w := []workload{
		xsd("postal code", `[0-9]{2}-[0-9]{3}`, `[0-9]{2}-[0-9]{3}`,
			values(&r, n, func(r *rng) string { return r.pick(digits, 2) + "-" + r.pick(digits, 3) }, junk)),
		xsd("tax number", `[1-9]((\d[1-9])|([1-9]\d))\d{7}`, `[1-9]((\p{Nd}[1-9])|([1-9]\p{Nd}))\p{Nd}{7}`,
			values(&r, n, func(r *rng) string { return r.pick("123456789", 3) + r.pick(digits, 7) }, junk)),
		xsd("date", `\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])`, `\p{Nd}{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\p{Nd}|3[01])`,
			values(&r, n, func(r *rng) string { return r.pick(digits, 4) + "-1" + r.pick("012", 1) + "-2" + r.pick(digits, 1) }, junk)),
		xsd("amount", `-?([1-9]\d{0,15}|0)(\.\d{1,2})?`, `-?([1-9]\p{Nd}{0,15}|0)(\.\p{Nd}{1,2})?`,
			values(&r, n, func(r *rng) string {
				return r.pick("123456789", 1) + r.pick(digits, r.intn(9)) + "." + r.pick(digits, 2)
			}, junk)),
		xsd("account number", `[A-Z]{2}[0-9]{2}[0-9A-Z]{10,30}`, `[A-Z]{2}[0-9]{2}[0-9A-Z]{10,30}`,
			values(&r, n, func(r *rng) string { return r.pick(upper, 2) + r.pick(digits, 2+10+r.intn(20)) }, junk)),
		xsd("token of name characters", `\i\c*`, `[\p{L}_:][\p{L}\p{Nd}._:\-]*`,
			values(&r, n, func(r *rng) string { return r.pick(lower, 1) + r.pick(lower+digits+"_-", r.intn(24)) }, func(r *rng) string { return r.pick(digits, 1) + r.pick(lower, 5) })),
		xsd("text up to 256 characters", `.{1,256}`, `.{1,256}`,
			values(&r, n, func(r *rng) string { return r.pick(lower+" ", 1+r.intn(256)) }, func(r *rng) string { return r.pick(lower+" ", 257+r.intn(100)) })),
		xsd("enumeration of 24 words", strings.Join(words[:24], "|"), strings.Join(words[:24], "|"),
			values(&r, n, func(r *rng) string { return words[r.intn(24)] }, junk)),
		xsd("letters, up to 1000 characters", `[\p{L}\p{N} ]{1,1000}`, `[\p{L}\p{N} ]{1,1000}`,
			values(&r, 20, func(r *rng) string { return r.pick(lower+" ", 700+r.intn(300)) }, func(r *rng) string { return r.pick(lower+" ", 1001+r.intn(100)) })),

		search("literal, absent", `payments received`, "", `payments received`, doc),
		search("literal, case-insensitive, absent", `payments received`, "i", `(?i)payments received`, doc),
		search("address", `[a-z]+@[a-z]+\.org`, "", `[a-z]+@[a-z]+\.org`, doc),
		search("address after digits, absent", `[0-9]+@[a-z]+\.com`, "", `[0-9]+@[a-z]+\.com`, doc),
		search("address before a digit, absent", `[a-z]+@[a-z]+\.com[0-9]`, "", `[a-z]+@[a-z]+\.com[0-9]`, doc),
		search("alternation of words, absent", `invoices|orders|payments`, "", `invoices|orders|payments`, doc),
		search("line of digits", `^\d+$`, "m", `(?m)^\p{Nd}+$`, doc),
		search("short text, date", `\d{4}-\d{2}-\d{2}`, "", `\p{Nd}{4}-\p{Nd}{2}-\p{Nd}{2}`, short),
		search("any characters then literal", `total.*zzz`, "s", `(?s)total.*zzz`, doc),

		{Name: "words", Group: "findall", Flavor: "xpath", Pattern: `[a-z0-9]+`, Go: `[a-z0-9]+`, Inputs: []string{short}, FindAll: true},
		{Name: "dates with groups", Group: "findall", Flavor: "xpath", Pattern: `(\d{4})-(\d{2})-(\d{2})`, Go: `(\p{Nd}{4})-(\p{Nd}{2})-(\p{Nd}{2})`, Inputs: []string{doc}, FindAll: true},
		{Name: "whitespace runs", Group: "findall", Flavor: "xpath", Pattern: `\s+`, Go: `[ \t\n\r]+`, Inputs: []string{short}, FindAll: true},
		// Expressions where the next character does not decide how to go on, and one with line anchors.
		{Name: "words ending in e", Group: "findall", Flavor: "xpath", Pattern: `([a-z]+)e `, Go: `([a-z]+)e `, Inputs: []string{short}, FindAll: true},
		{Name: "lines", Group: "findall", Flavor: "xpath", Pattern: `^(.+)$`, Flags: "m", Go: `(?m)^(.+)$`, Inputs: []string{short}, FindAll: true},

		{Name: "a{1000}", Group: "counters", Flavor: "xsd", Pattern: `a{1000}`, Go: `^(?:a{1000})$`, Inputs: []string{strings.Repeat("a", 1000), strings.Repeat("a", 999)}},
		{Name: "(ab){50,500}", Group: "counters", Flavor: "xsd", Pattern: `(ab){50,500}`, Go: `^(?:(ab){50,500})$`, Inputs: []string{strings.Repeat("ab", 400)}},
		{Name: "search q.{0,200}Z, absent", Group: "counters", Flavor: "xpath", Pattern: `q.{0,200}Z`, Go: `q.{0,200}Z`, Inputs: []string{doc[:1<<16]}},
		{Name: "search [0-9]{3,6}x", Group: "counters", Flavor: "xpath", Pattern: `[0-9]{3,6}x`, Go: `[0-9]{3,6}x`, Inputs: []string{doc}},

		{Name: "(a|aa)*b on 10000 a", Group: "adversarial", Flavor: "xsd", Pattern: `(a|aa)*b`, Go: `^(?:(a|aa)*b)$`, Inputs: []string{strings.Repeat("a", 10000)}},
		{Name: "(a*)*b on 10000 a", Group: "adversarial", Flavor: "xsd", Pattern: `(a*)*b`, Go: `^(?:(a*)*b)$`, Inputs: []string{strings.Repeat("a", 10000)}},
		{Name: "(a?){30}a{30} on 30 a", Group: "adversarial", Flavor: "xsd", Pattern: `(a?){30}a{30}`, Go: `^(?:(a?){30}a{30})$`, Inputs: []string{strings.Repeat("a", 30)}},
		{Name: "(x+x+)+y on 2000 x", Group: "adversarial", Flavor: "xpath", Pattern: `(x+x+)+y`, Go: `(x+x+)+y`, Inputs: []string{strings.Repeat("x", 2000)}},
	}
	// The same expressions compiled on every pass and run on a tenth of the values: a validator that sees a
	// schema once and a short document pays mostly for this.
	for _, v := range w[:9] {
		v.Group, v.Cold = "compile and validate", true
		v.Inputs = v.Inputs[:len(v.Inputs)/10]
		w = append(w, v)
	}
	return w
}

// engine is a compiled expression of one candidate.
type engine interface {
	match(s string) (bool, error)
	// findAll returns a checksum of all matches: for each, the number of groups including the whole match
	// plus the start and the end of the whole match.
	findAll(s string) (int, error)
}

type candidate struct {
	name    string
	version string // module path whose version goes into the header; empty for the Go release and this repository
	compile func(w workload) (engine, error)
}

type ours struct{ re *regex.Regexp }

func (e ours) match(s string) (bool, error) { return e.re.MatchString(s) }
func (e ours) findAll(s string) (int, error) {
	all, err := e.re.FindAll(s)
	sum := 0
	for _, m := range all {
		sum += len(m)/2 + m[0] + m[1]
	}
	return sum, err
}

// stdlike is the part of the API of regexp that the candidates modelled on it share.
type stdlike interface {
	MatchString(s string) bool
	FindAllStringSubmatchIndex(s string, n int) [][]int
}

type std struct{ re stdlike }

func (e std) match(s string) (bool, error) { return e.re.MatchString(s), nil }
func (e std) findAll(s string) (int, error) {
	sum := 0
	for _, m := range e.re.FindAllStringSubmatchIndex(s, -1) {
		sum += len(m)/2 + m[0] + m[1]
	}
	return sum, nil
}

// backtracking is regexp2. It has no bound on time, so every match gets a timeout; a workload that reaches it
// is reported as "timeout". Its positions count characters, which on the inputs here (ASCII) equals bytes.
type backtracking struct{ re *regexp2.Regexp }

func (e backtracking) match(s string) (bool, error) { return e.re.MatchString(s) }
func (e backtracking) findAll(s string) (int, error) {
	sum := 0
	m, err := e.re.FindStringMatch(s)
	for m != nil && err == nil {
		sum += m.GroupCount() + m.Index + m.Index + m.Length
		m, err = e.re.FindNextMatch(m)
	}
	return sum, err
}

const timeout = 5 * time.Second

func candidates() []candidate {
	return []candidate{
		{"goregexgo", "", func(w workload) (engine, error) {
			if w.Flavor == "xsd" {
				re, err := regex.CompileXSD(w.Pattern, regex.XSDOptions{})
				return ours{re}, err
			}
			flags, ok := regex.ParseFlags(w.Flags)
			if !ok {
				return nil, fmt.Errorf("flags %q", w.Flags)
			}
			re, err := regex.CompileXPath(w.Pattern, flags)
			return ours{re}, err
		}},
		{"regexp", "", func(w workload) (engine, error) {
			re, err := regexp.Compile(w.Go)
			return std{re}, err
		}},
		{"grafana/regexp", "github.com/grafana/regexp", func(w workload) (engine, error) {
			re, err := grafana.Compile(w.Go)
			return std{re}, err
		}},
		{"coregex", "github.com/coregx/coregex", func(w workload) (engine, error) {
			re, err := coregex.Compile(w.Go)
			return std{re}, err
		}},
		{"go-re2", "github.com/wasilibs/go-re2", func(w workload) (engine, error) {
			re, err := re2.Compile(w.Go)
			return std{re}, err
		}},
		{"regexp2", "github.com/dlclark/regexp2", func(w workload) (engine, error) {
			re, err := regexp2.Compile(w.Go, regexp2.RE2)
			if err != nil {
				return nil, err
			}
			re.MatchTimeout = timeout
			return backtracking{re}, nil
		}},
	}
}

// pass runs the workload once on a compiled expression (or, for a cold workload, compiles it first) and returns
// the checksum of the answers.
func pass(c candidate, w workload, e engine) (int, error) {
	if w.Cold {
		var err error
		if e, err = c.compile(w); err != nil {
			return 0, err
		}
	}
	sum := 0
	for _, s := range w.Inputs {
		if w.FindAll {
			n, err := e.findAll(s)
			if err != nil {
				return 0, err
			}
			sum += n
			continue
		}
		ok, err := e.match(s)
		if err != nil {
			return 0, err
		}
		if ok {
			sum++
		}
	}
	return sum, nil
}

type result struct {
	ns     float64 // median of the runs, nanoseconds per pass over the inputs
	allocs int64
	bytes  int64
	sum    int
	fail   string // why there is no measurement: "no compile", "timeout" or "error"
}

func measure(c candidate, w workload, runs int) result {
	e, err := c.compile(w)
	if err != nil {
		return result{fail: "no compile"}
	}
	// One pass outside the measurement: a candidate that fails or takes longer than the timeout is not measured.
	start := time.Now()
	sum, err := pass(c, w, e)
	if err != nil || time.Since(start) > timeout {
		if err == nil || strings.Contains(err.Error(), "timeout") {
			return result{fail: "timeout"}
		}
		return result{fail: "error"}
	}
	res := result{sum: sum}
	times := make([]float64, 0, runs)
	for range runs {
		b := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err = pass(c, w, e); err != nil {
					b.Fatal(err)
				}
			}
		})
		times = append(times, float64(b.T.Nanoseconds())/float64(b.N))
		res.allocs, res.bytes = b.AllocsPerOp(), b.AllocedBytesPerOp()
	}
	slices.Sort(times)
	res.ns = times[len(times)/2]
	return res
}

// versions lists the versions of the candidates that are modules, from the build information of this binary.
func versions(cands []candidate) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	var out []string
	for _, c := range cands {
		for _, d := range info.Deps {
			if c.version != "" && d.Path == c.version {
				out = append(out, c.name+" "+d.Version)
			}
		}
	}
	return strings.Join(out, ", ")
}

func main() {
	runs := flag.Int("runs", 5, "runs per measurement; the median is reported")
	filter := flag.String("filter", "", "only workloads whose group or name contains this text")
	only := flag.String("candidates", "", "only these candidates besides goregexgo, separated by commas")
	tsv := flag.String("tsv", "", "also write the raw result to this file")
	note := flag.String("note", "", "text for the header of the result: the commit and the machine")
	summary := flag.String("summary", "", "print the ratios of this recorded result by group and exit")
	flag.Parse()
	if *summary != "" {
		if err := summarize(*summary); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	cands := candidates()
	if *only != "" {
		cands = slices.DeleteFunc(cands, func(c candidate) bool {
			return c.name != "goregexgo" && !slices.Contains(strings.Split(*only, ","), c.name)
		})
	}
	var out strings.Builder
	fmt.Fprintf(&out, "# %s, %s/%s, %s, %d runs, median; %s\n", time.Now().UTC().Format("2006-01-02"), runtime.GOOS, runtime.GOARCH, runtime.Version(), *runs, *note)
	fmt.Fprintf(&out, "# candidates: goregexgo (this repository), regexp (the Go release), %s\n", versions(cands))
	fmt.Fprintln(&out, "# ns: nanoseconds for one pass over the inputs of the workload; a word in place of a number: no measurement")
	fmt.Fprintln(&out, "# (no compile: the candidate rejects the expression; timeout: one pass takes more than 5 s; differs: another answer than goregexgo)")
	fmt.Fprint(&out, "group\tworkload\tinput bytes")
	for _, c := range cands {
		fmt.Fprintf(&out, "\t%s ns\t%s allocs\t%s bytes", c.name, c.name, c.name)
	}
	fmt.Fprintln(&out)
	failed := false
	for _, w := range workloads() {
		if !strings.Contains(w.Group, *filter) && !strings.Contains(w.Name, *filter) {
			continue
		}
		size := 0
		for _, s := range w.Inputs {
			size += len(s)
		}
		line := fmt.Sprintf("%s\t%s\t%d", w.Group, w.Name, size)
		var first result
		for i, c := range cands {
			r := measure(c, w, *runs)
			if i == 0 {
				first = r
				if r.fail != "" {
					fmt.Fprintf(os.Stderr, "%s: goregexgo: %s\n", w.Name, r.fail)
					os.Exit(1)
				}
			}
			if r.fail == "" && r.sum != first.sum {
				fmt.Fprintf(os.Stderr, "%s: %s answers %d, goregexgo %d\n", w.Name, c.name, r.sum, first.sum)
				r.fail = "differs"
				failed = failed || c.name == "regexp"
			}
			if r.fail != "" {
				line += fmt.Sprintf("\t%s\t\t", r.fail)
				continue
			}
			line += fmt.Sprintf("\t%.0f\t%d\t%d", r.ns, r.allocs, r.bytes)
		}
		fmt.Println(line)
		out.WriteString(line + "\n")
	}
	if *tsv != "" {
		if err := os.WriteFile(*tsv, []byte(out.String()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if failed {
		os.Exit(1)
	}
}

// summarize reads a recorded result and prints, for every other candidate and every group of workloads: the
// number of workloads, how many the candidate has no measurement for, in how many of the measured ones
// goregexgo is the faster one, and the smallest, the geometric mean and the largest ratio (time of goregexgo
// divided by time of the candidate, so below 1 goregexgo is faster).
func summarize(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var names []string
	type key struct{ cand, group string }
	ratios := map[key][]float64{}
	missing := map[key]int{}
	var groups []string
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Split(line, "\t")
		if strings.HasPrefix(line, "#") || len(f) < 6 {
			continue
		}
		if f[0] == "group" {
			for i := 3; i < len(f); i += 3 {
				names = append(names, strings.TrimSuffix(f[i], " ns"))
			}
			continue
		}
		if !slices.Contains(groups, f[0]) {
			groups = append(groups, f[0])
		}
		ours, err := strconv.ParseFloat(f[3], 64)
		if err != nil {
			return fmt.Errorf("line %q is not a result", line)
		}
		for i := 1; i < len(names) && 3+3*i < len(f); i++ {
			k := key{names[i], f[0]}
			theirs, err := strconv.ParseFloat(f[3+3*i], 64)
			if err != nil {
				missing[k]++
				continue
			}
			ratios[k] = append(ratios[k], ours/theirs)
		}
	}
	if len(names) < 2 {
		return errors.New("no candidates in the result")
	}
	fmt.Println("candidate\tgroup\tworkloads\tnot measured\tgoregexgo faster\tsmallest ratio\tgeometric mean\tlargest ratio\ttime relative to goregexgo")
	for _, name := range names[1:] {
		for _, g := range groups {
			k := key{name, g}
			rs := ratios[k]
			if len(rs) == 0 {
				fmt.Printf("%s\t%s\t%d\t%d\t\t\t\t\t\n", name, g, missing[k], missing[k])
				continue
			}
			faster, logs := 0, 0.0
			for _, r := range rs {
				if r < 1 {
					faster++
				}
				logs += math.Log(r)
			}
			mean := math.Exp(logs / float64(len(rs)))
			// Ostatnia kolumna to odwrotność średniej: czas kandydata jako wielokrotność czasu goregexgo,
			// w tej postaci podaje go tabela w README.
			relative := strconv.FormatFloat(1/mean, 'f', 0, 64)
			if 1/mean < 10 {
				relative = strconv.FormatFloat(1/mean, 'f', 1, 64)
			}
			fmt.Printf("%s\t%s\t%d\t%d\t%d\t%.2f\t%.2f\t%.2f\t%s\n", name, g, len(rs)+missing[k], missing[k], faster, slices.Min(rs), mean, slices.Max(rs), relative)
		}
	}
	return nil
}
