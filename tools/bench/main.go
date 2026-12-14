// Command bench measures goregexgo against the regexp package of Go on a fixed set of expressions and inputs.
// Every input is generated here from a fixed seed, so a run needs nothing but this repository. The method is
// described in docs/methodology.md.
//
//	go run . [-runs 5] [-filter text] [-tsv file] [-note text]
//	go run . -summary file     the ratios of a recorded result, by group
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/goregexgo/regex"
)

// workload is one expression with its inputs. Both candidates run with their default limits. Pattern is written in the flavour named by Flavor; Go is the
// same expression for the regexp package (for the XSD flavour anchored at both ends).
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
		xsd("token of name characters", `\i\c*`, `[\pL_:][\pL\p{Nd}._:\-]*`,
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
		search("alternation of words, absent", `invoices|orders|payments`, "", `invoices|orders|payments`, doc),
		search("line of digits", `^\d+$`, "m", `(?m)^\p{Nd}+$`, doc),
		search("short text, date", `\d{4}-\d{2}-\d{2}`, "", `\p{Nd}{4}-\p{Nd}{2}-\p{Nd}{2}`, short),
		search("any characters then literal", `total.*zzz`, "s", `(?s)total.*zzz`, doc),

		{Name: "words", Group: "findall", Flavor: "xpath", Pattern: `[a-z0-9]+`, Go: `[a-z0-9]+`, Inputs: []string{short}, FindAll: true},
		{Name: "dates with groups", Group: "findall", Flavor: "xpath", Pattern: `(\d{4})-(\d{2})-(\d{2})`, Go: `(\p{Nd}{4})-(\p{Nd}{2})-(\p{Nd}{2})`, Inputs: []string{doc}, FindAll: true},
		{Name: "whitespace runs", Group: "findall", Flavor: "xpath", Pattern: `\s+`, Go: `[ \t\n\r]+`, Inputs: []string{short}, FindAll: true},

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

type candidate struct {
	name string
	// prepare compiles the workload and returns a function that runs it once and reports a checksum of the
	// answers (matches found), so that candidates can be compared.
	prepare func(w workload) (func() int, error)
}

func candidates() []candidate {
	return []candidate{
		{"goregexgo", func(w workload) (func() int, error) {
			var re *regex.Regexp
			var err error
			if w.Flavor == "xsd" {
				re, err = regex.CompileXSD(w.Pattern, regex.XSDOptions{})
			} else {
				flags, ok := regex.ParseFlags(w.Flags)
				if !ok {
					return nil, fmt.Errorf("flags %q", w.Flags)
				}
				re, err = regex.CompileXPath(w.Pattern, flags)
			}
			if err != nil {
				return nil, err
			}
			return func() int {
				sum := 0
				if w.Cold {
					re, _ = regex.CompileXSD(w.Pattern, regex.XSDOptions{})
				}
				for _, s := range w.Inputs {
					if w.FindAll {
						all, err := re.FindAll(s)
						if err != nil {
							panic(err)
						}
						for _, m := range all {
							sum += len(m)/2 + m[0] + m[1]
						}
						continue
					}
					ok, err := re.MatchString(s)
					if err != nil {
						panic(err)
					}
					if ok {
						sum++
					}
				}
				return sum
			}, nil
		}},
		{"regexp", func(w workload) (func() int, error) {
			re, err := regexp.Compile(w.Go)
			if err != nil {
				return nil, err
			}
			return func() int {
				sum := 0
				if w.Cold {
					re = regexp.MustCompile(w.Go)
				}
				for _, s := range w.Inputs {
					if w.FindAll {
						for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
							sum += len(m)/2 + m[0] + m[1]
						}
						continue
					}
					if re.MatchString(s) {
						sum++
					}
				}
				return sum
			}, nil
		}},
	}
}

type result struct {
	ns     float64 // median of the runs, nanoseconds per pass over the inputs
	allocs int64
	bytes  int64
	sum    int
}

func measure(run func() int, runs int) result {
	var res result
	times := make([]float64, 0, runs)
	for range runs {
		b := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				res.sum = run()
			}
		})
		times = append(times, float64(b.T.Nanoseconds())/float64(b.N))
		res.allocs, res.bytes = b.AllocsPerOp(), b.AllocedBytesPerOp()
	}
	slices.Sort(times)
	res.ns = times[len(times)/2]
	return res
}

func main() {
	runs := flag.Int("runs", 5, "runs per measurement; the median is reported")
	filter := flag.String("filter", "", "only workloads whose group or name contains this text")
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
	var out strings.Builder
	fmt.Fprintf(&out, "# %s, %s/%s, %s, %d runs, median; %s\n", time.Now().UTC().Format("2006-01-02"), runtime.GOOS, runtime.GOARCH, runtime.Version(), *runs, *note)
	fmt.Fprintln(&out, "# ns: nanoseconds for one pass over the inputs of the workload; ratio: goregexgo ns divided by regexp ns")
	fmt.Fprint(&out, "group\tworkload\tinput bytes")
	for _, c := range cands {
		fmt.Fprintf(&out, "\t%s ns\t%s allocs\t%s bytes", c.name, c.name, c.name)
	}
	fmt.Fprint(&out, "\tratio\n")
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
		var rs []result
		for _, c := range cands {
			run, err := c.prepare(w)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %s: %v\n", w.Name, c.name, err)
				os.Exit(1)
			}
			r := measure(run, *runs)
			rs = append(rs, r)
			line += fmt.Sprintf("\t%.0f\t%d\t%d", r.ns, r.allocs, r.bytes)
		}
		if rs[0].sum != rs[1].sum {
			fmt.Fprintf(os.Stderr, "%s: answers differ: %d and %d\n", w.Name, rs[0].sum, rs[1].sum)
			failed = true
		}
		line += fmt.Sprintf("\t%.2f\n", rs[0].ns/rs[1].ns)
		fmt.Print(line)
		out.WriteString(line)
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

// summarize reads a recorded result and prints, for every group of workloads, how many there are, in how many
// goregexgo is the faster one, and the smallest, the geometric mean and the largest of the ratios.
func summarize(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	type group struct {
		name   string
		ratios []float64
	}
	var groups []*group
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Split(line, "\t")
		if strings.HasPrefix(line, "#") || len(f) < 10 || f[0] == "group" {
			continue
		}
		ours, err1 := strconv.ParseFloat(f[3], 64)
		theirs, err2 := strconv.ParseFloat(f[6], 64)
		if err1 != nil || err2 != nil {
			return fmt.Errorf("line %q is not a result", line)
		}
		if len(groups) == 0 || groups[len(groups)-1].name != f[0] {
			groups = append(groups, &group{name: f[0]})
		}
		g := groups[len(groups)-1]
		g.ratios = append(g.ratios, ours/theirs)
	}
	fmt.Println("group\tworkloads\tgoregexgo faster\tsmallest ratio\tgeometric mean\tlargest ratio")
	for _, g := range groups {
		faster, logs := 0, 0.0
		for _, r := range g.ratios {
			if r < 1 {
				faster++
			}
			logs += math.Log(r)
		}
		fmt.Printf("%s\t%d\t%d\t%.2f\t%.2f\t%.2f\n", g.name, len(g.ratios), faster, slices.Min(g.ratios), math.Exp(logs/float64(len(g.ratios))), slices.Max(g.ratios))
	}
	return nil
}
