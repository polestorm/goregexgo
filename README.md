# goregexgo

A regular expression engine in pure Go for the regular expressions of XPath 3.1 and XML Schema, written from the
W3C recommendations and the Unicode standards. It does not use the `regexp` package of the standard library, has
no cgo and no dependencies outside the standard library.

**Not released.** Both flavours compile and match, including back-references, but nothing has been tagged, the
engine is not yet a dependency of the libraries it is written for, and the API may still change.

Compared with the `regexp` package of Go 1.26.6 (time of goregexgo divided by time of `regexp`, so below 1
goregexgo is faster; 2026-12-14, Apple M4)[^1]:

| | Workloads | goregexgo faster in | Smallest ratio | Geometric mean | Largest ratio | |
|---|---|---|---|---|---|---|
| Validating short values against an expression | 9 | 9 | 0.09 | 0.25 | 0.58 | 🥇 goregexgo |
| Searching 1 MB of text for a match | 7 | 6 | 0.06 | 0.15 | 1.02 | 🥇 goregexgo |
| Finding all matches with their groups | 3 | 2 | 0.27 | 0.53 | 1.24 | 🥇 goregexgo |
| Counted repetition up to 1000 | 4 | 4 | 0.07 | 0.12 | 0.20 | 🥇 goregexgo |
| Expressions that are exponential for a backtracking engine | 4 | 4 | 0.01 | 0.04 | 0.09 | 🥇 goregexgo |
| Compiling an expression and using it a few times | 9 | 4 | 0.31 | 0.93 | 1.81 | about equal |
| Back-references, `(a)\1` | | | | | | goregexgo only |
| Counted repetition above 1000, `a{5000}` | | | | | | goregexgo only |
| Replacing, splitting, matching on bytes, named groups, Perl syntax | | | | | | `regexp` only |

[^1]: The workloads, the tool and the method are in [docs/methodology.md](docs/methodology.md), the recorded
    result in [docs/bench/2026-12-14.tsv](docs/bench/2026-12-14.tsv); `go run . -summary` in `tools/bench`
    prints this table from it. Only `regexp` is measured so far, on one machine.

## Why goregexgo

The go\*go libraries match XSD and XPath regular expressions today by translating them to the syntax of Go's
`regexp`. That works and runs in linear time, but:

- `regexp` has no back-references (`(a)\1`), which XPath requires;
- its multi-line anchors differ from what XPath specifies for a string that ends with a newline;
- counted repetition above 1000 has to be expanded into copies, and very large counts cannot be compiled;
- the result depends on the version of Go, because the Unicode tables and details of `regexp` change with it.

What goregexgo is meant to give, and what it will not:

| | Planned for v0.1.0 |
|---|---|
| Flavours | XPath 3.1 (F&O 3.1, section 5.6) and XSD 1.0 (Part 2, appendix F) |
| Expressions without back-references | matched without backtracking, in time linear in the length of the input; yes-or-no answers from a table of transitions |
| Expressions with back-references | matched by backtracking under a step budget given by the caller; running out of budget is an error with a fixed code, never a hang |
| Limits | pattern length, nesting and program size, each with a fixed error code |
| Not planned for v0.1.0 | look-ahead and look-behind, named groups, POSIX classes, matching on bytes, replacing and splitting, a Perl or RE2 flavour |

Where it is weaker:

- finding all matches when they are short and dense (every word of a text) is about a quarter slower than
  `regexp`, and compiling an expression that is then used only a few times can be up to 1.8 times slower;
- counted repetition too large to be copied (above about 2000 copies) is matched with counters kept in a
  dictionary of states, which is slow, and when such an expression is searched for anywhere in a long input
  the answer can be the error `budget` instead of a result;
- a compiled expression keeps a table of up to 1 MB for each goroutine matching with it at the same time;
- only two flavours, and no replacing or splitting: `regexp` is a general library, this is not;
- until the family has its own Unicode tables, the character categories come from the `unicode` package of Go
  and follow its version.

## Contents

| Path | What |
|---|---|
| `regex/` | the public package |
| `internal/` | the flavour parser, Unicode tables, and the core: character sets, expression tree, compiler, matcher; project-wide tests |
| `tools/` | separate modules: `fetch` downloads and verifies the test data of `testdata/sources.json`, `gentables` generates the Unicode block and XML name tables, `bench` measures the engine against Go's `regexp` |
| `testdata/` | the manifest of fetched files and the list of known failures of the QT3 test set |
| `requirements/` | the requirements, each with an identifier that tests refer to |
| `docs/adr/` | decisions; `0001` is the scope and the criteria of the first release |
| `docs/` | plan, provenance, error codes, test log, changelog |

## Usage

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

Stage 5 of 5 in progress (2026-12-14), not released. The XPath 3.1 and XSD 1.0 flavours compile to one program.
A yes-or-no question about an expression without large counters is answered from a table of transitions built
while matching; positions of matches and groups come from matching all alternatives side by side, without
backtracking. An expression with a back-reference is matched by backtracking under a budget of steps, and
answers with the error `budget` when the budget runs out. All 1,002 test cases of the W3C test set
`fn/matches.re.xml` that apply to XPath 3.1 pass on the engine alone. The core is tested against Go's `regexp`
on random expression trees ([docs/differences.md](docs/differences.md) lists where the two differ on purpose),
and the ways of matching against each other and against a small reference interpreter. `goxpath3go` and
`goxsdgo` have both run their test suites on the engine without a regression, in working copies; neither
depends on it yet. Not done yet: the release fuzzing and the first tag. Fuzzing campaigns and corpus runs are
recorded in the [test log](docs/test-log.md). The plan is in [docs/roadmap.md](docs/roadmap.md).

## The test corpus

The files by other authors are not stored here: `testdata/sources.json` pins each by address and SHA-256, and
`go -C tools/fetch run . -root ../..` downloads and verifies them ([testdata/README.md](testdata/README.md)).
Today that is the test set `fn/matches.re.xml` of the W3C QT3 test suite, which the tests run on the engine
without an XPath processor, and the Unicode and XML files the tables are generated from. Tests moved from
`goxpath3go` and `goxsdgo` and the differential test against Go's `regexp` need no fetched data. Planned: four
more QT3 test sets and the regular expression groups of the W3C XML Schema test suite, through the two
libraries that will use the engine.

## How the comparison was measured

`tools/bench` runs 36 workloads on goregexgo and on Go's `regexp`: the same expression written for each, inputs
generated from a fixed seed, the answers of the two compared, the median of five runs. The workloads, the
commands and what the comparison does not show are in [docs/methodology.md](docs/methodology.md); the recorded
result is [docs/bench/2026-12-14.tsv](docs/bench/2026-12-14.tsv).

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
