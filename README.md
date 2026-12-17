# goregexgo

A regular expression engine in pure Go for the regular expressions of XPath 3.1 and XML Schema, written from the
W3C recommendations and the Unicode standards. It does not use the `regexp` package of the standard library, has
no cgo and no dependencies outside the standard library.

Compared with five other engines for Go: the time each needs for the same work, as a multiple of the time of
goregexgo, so goregexgo is 1 and a lower number is faster (2026-12-17, Apple M4,
the code of the v0.3.0 candidate, `dd5ee30`)[^1]:

| | goregexgo | `regexp` (Go 1.26.6) | `grafana/regexp` | `coregex` | `go-re2` | `regexp2` |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Validating short values against an expression | 1 🥇 | 4.7 | 4.6 | 20[^2] | 3.9 | 6.7 |
| Searching 1 MB of text for a match | 1 🥇 | 10 | 10 | 2.7 | 2.0 | 19 |
| Finding all matches with their groups | 1 🥇 | 4.6 | 4.7 | 10 | 3.7 | 6.7 |
| Counted repetition up to 1000 | 1 🥇 | 30 | 31 | 13[^2] | 5.8 | 20 |
| Expressions that are exponential for a backtracking engine | 1 🥇 | 698 | 698 | 2.6 | 53 | no result[^3] |
| Compiling an expression and using it a few times | 1 | 1.8 | 1.8 | 21[^2] | 27 | 0.8 🥇 |
| Back-references, `(a)\1` | yes | no | no | no | no | yes |
| Counted repetition above 1000, `a{5000}` | yes | no | no | no | no | not measured |
| Replacing, splitting, matching on bytes, named groups, Perl syntax | no | yes | yes | yes | yes | yes |

Each of the six rows with numbers is an average over several different tasks of that kind (three to nine;
the geometric mean of the ratios of the times). The medal goes to the engine the average favours; that does
not mean it won every task of the row. Where another engine is faster in a single task is listed under
"Where it is weaker" below, and every measurement is in the recorded result.

[^1]: The candidates and their versions, the workloads, the tool and the method are in
    [docs/methodology.md](docs/methodology.md), the recorded result in
    [docs/bench/2026-12-17-dd5ee30.tsv](docs/bench/2026-12-17-dd5ee30.tsv) (v0.2.0:
    [docs/bench/2026-12-15-95b75b2.tsv](docs/bench/2026-12-15-95b75b2.tsv), v0.1.0:
    [docs/bench/2026-12-15-0cb6e9e.tsv](docs/bench/2026-12-15-0cb6e9e.tsv)); `go run . -summary` in
    `tools/bench` prints these numbers from it (the last column). One machine, one run of the tool.
[^2]: `coregex` v0.12.24 is left out of the workloads where it gave no usable result: in two of the nine
    validation expressions its answers differ from those of the other five engines, and in two workloads one
    pass took more than 5 s. Newer versions of `coregex` need Go 1.27 and were not measured.
[^3]: `regexp2` backtracks; each of the four workloads took more than the 5 s allowed for one pass.

## Why goregexgo

The go\*go libraries match XSD and XPath regular expressions today by translating them to the syntax of Go's
`regexp`. That works and runs in linear time, but:

- `regexp` has no back-references (`(a)\1`), which XPath requires;
- its multi-line anchors differ from what XPath specifies for a string that ends with a newline;
- counted repetition above 1000 has to be expanded into copies, and very large counts cannot be compiled;
- the result depends on the version of Go, because the Unicode tables and details of `regexp` change with it.

What goregexgo gives, and what it does not:

| | v0.2.0 |
|---|---|
| Flavours | XPath 3.1 (F&O 3.1, section 5.6) and XSD 1.0 (Part 2, appendix F) |
| Expressions without back-references | matched without backtracking, in time linear in the length of the input; yes-or-no answers from a table of transitions |
| Expressions with back-references | matched by backtracking under a step budget given by the caller; running out of budget is an error with a fixed code, never a hang |
| Limits | pattern length, nesting and program size, each with a fixed error code |
| Not in v0.2.0 | look-ahead and look-behind, named groups, POSIX classes, matching on bytes, replacing and splitting, a Perl or RE2 flavour |

Where it is weaker:

- compiling an expression that is then used only a few times is slower than in `regexp` in two of nine cases
  (up to 1.2 times) and slower than in `regexp2` in four (up to 4.8 times);
- finding all matches of an expression where several threads live at once (`a.*b|a`, `([a-z]+)e `) reads the
  input backwards first and is linear only for inputs up to 1 MB; on a longer input it goes the older way, which
  can take time quadratic in the length and then ends with the error `budget`;
- `coregex` answers `(a*)*b` on a text with no `b` in 8 ns, goregexgo in 125 ns (`regexp`: 131,000 ns);
- searching a long text for an expression that begins with a class and has a literal further on is slower than in
  `coregex` (three workloads, up to 1.6 times) and, in one of them, than in `go-re2` (1.3 times); a search
  without regard to case is 1.4 times slower than in `go-re2`; searching for a literal that is not there is
  about level with `regexp` (3% slower in the recorded run);
- counted repetition too large to be copied (above about 2000 copies) is answered in linear time by
  `MatchString` when it has a range (`.{0,65535}`) or a body of one character (`x{3000}`); an exact large count
  of a longer body (`(a|aa){12000}`), and `FindAll` with a large counter that does match somewhere in a long
  input, can still end with the error `budget` instead of a result;
- a compiled expression keeps a table of up to 1 MB for each goroutine matching with it at the same time;
- only two flavours, and no replacing or splitting: `regexp` is a general library, this is not;
- until the family has its own Unicode tables, the character categories come from the `unicode` package of Go
  and follow its version.

## Contents

| Path | What |
|---|---|
| `regex/` | the public package |
| `internal/` | the flavour parser, Unicode tables, and the core: character sets, expression tree, compiler, matcher; project-wide tests |
| `tools/` | separate modules: `fetch` downloads and verifies the test data of `testdata/sources.json`, `gentables` generates the Unicode block and XML name tables, `bench` measures the engine against Go's `regexp` and four other engines |
| `testdata/` | the manifest of fetched files and the list of known failures of the QT3 test set |
| `requirements/` | the requirements, each with an identifier that tests refer to |
| `api/` | the public API as text; a test compares it with the code, so a change of the API shows in a review |
| `docs/adr/` | decisions; `0001` is the scope and the criteria of the first release |
| `docs/` | plan, provenance, error codes, test log, changelog |

## Usage

`go get github.com/polestorm/goregexgo@v0.2.0`, Go 1.26 or later; the package is
`github.com/polestorm/goregexgo/regex`.

```go
re, err := regex.CompileXPath(`(\d{4})-(\d{2})`, regex.Flags{})
if err != nil {
	var e *regex.Error
	if errors.As(err, &e) {
		// e.Code is fixed ("syntax", "too-large", ...); e.Offset points into the pattern
	}
	return err
}
matches, err := re.FindAll("from 2026-11 to 2026-12")
// [[5 12 5 9 10 12] [16 23 16 20 21 23]]: byte offsets of the match and of each group

xsd, err := regex.CompileXSD(`[A-Z]{2}\d{10}`, regex.XSDOptions{})
ok, err := xsd.MatchString("PL1234567890") // an XSD expression matches the whole input
```

Matching returns an error only with the code `budget`: an expression with very large counted repetitions may
need more work on a given input than the limits allow, and the library then says so instead of answering
([docs/errors.md](docs/errors.md)). `WithLimits` changes the limits. Replacing and splitting are left to the
caller, on top of `FindAll`.

## Status

**v0.2.0 (2026-12-16).** Both flavours compile and match, including back-references. v0.2.0 is about speed:
searching for strings every match must contain, finding all matches with one thread where the expression allows
it, and cheaper compilation; answers and positions are the same as in v0.1.0, and so is the API
([docs/CHANGELOG.md](docs/CHANGELOG.md)). The engine is not yet a dependency of the libraries it is written for,
and the API may still change.

The XPath 3.1 and XSD 1.0 flavours compile to one program.
A yes-or-no question about an expression without large counters is answered from a table of transitions built
while matching; positions of matches and groups come from matching all alternatives side by side, without
backtracking. An expression with a back-reference is matched by backtracking under a budget of steps, and
answers with the error `budget` when the budget runs out. All 1,002 test cases of the W3C test set
`fn/matches.re.xml` that apply to XPath 3.1 pass on the engine alone. The core is tested against Go's `regexp`
on random expression trees ([docs/differences.md](docs/differences.md) lists where the two differ on purpose),
and the ways of matching against each other and against a small reference interpreter. `goxpath3go` and
`goxsdgo` have both run their test suites on the engine without a regression, in working copies; neither
depends on it yet. The library code of the release (`95b75b2`) was fuzzed for 96 core-hours, 24 for each of
its four fuzzers, the longest run 4 hours 48 minutes of wall-clock time, with no finding; with the campaigns on
earlier commits since v0.1.0 the fuzzers ran for 207 core-hours for this release. The same results, to the step count, come out on macOS and Linux,
on arm64, amd64 and 32-bit x86 (a digest of a fixed set of expressions and inputs is part of the tests),
and the test workflow runs them on Linux, macOS and Windows with Go 1.26 and Go 1.27. Fuzzing campaigns and corpus runs are
recorded in the [test log](docs/test-log.md). The plan is in [docs/roadmap.md](docs/roadmap.md); the next steps are `FindAll` for
expressions where several threads live at once and searching from a literal in the middle of an expression.

## The test corpus

The files by other authors are not stored here: `testdata/sources.json` pins each by address and SHA-256, and
`go -C tools/fetch run . -root ../..` downloads and verifies them ([testdata/README.md](testdata/README.md)).
Today that is the test set `fn/matches.re.xml` of the W3C QT3 test suite, which the tests run on the engine
without an XPath processor, and the Unicode and XML files the tables are generated from. Tests moved from
`goxpath3go` and `goxsdgo` and the differential test against Go's `regexp` need no fetched data. Planned: four
more QT3 test sets and the regular expression groups of the W3C XML Schema test suite, through the two
libraries that will use the engine.

## How the comparison was measured

`tools/bench` runs 40 workloads on goregexgo and on five other engines (`regexp`, `grafana/regexp`, `coregex`,
`go-re2`, `regexp2`): the same expression written for each, inputs generated from a fixed seed, the answers
compared with those of goregexgo, the median of five runs. The workloads, the
commands and what the comparison does not show are in [docs/methodology.md](docs/methodology.md); the recorded
result is [docs/bench/2026-12-17-dd5ee30.tsv](docs/bench/2026-12-17-dd5ee30.tsv), measured at `dd5ee30`, the library
code of the v0.3.0 candidate; that of v0.2.0 is [docs/bench/2026-12-15-95b75b2.tsv](docs/bench/2026-12-15-95b75b2.tsv)
and that of v0.1.0 [docs/bench/2026-12-15-0cb6e9e.tsv](docs/bench/2026-12-15-0cb6e9e.tsv).

## Documentation

- [Scope and release criteria](docs/adr/0001-scope-and-acceptance.md) (in Polish, as all decision records)
- [Plan](docs/roadmap.md) (in Polish)
- [Provenance](docs/provenance.md): what the code is written from and what we do not read
- [Differences from Go's regexp](docs/differences.md)
- [How the comparison is measured](docs/methodology.md)
- [Error codes](docs/errors.md)
- [Test log](docs/test-log.md)
- [Changelog](docs/CHANGELOG.md)

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
