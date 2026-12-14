# goregexgo

A regular expression engine in pure Go for the regular expressions of XPath 3.1 and XML Schema, written from the
W3C recommendations and the Unicode standards. It does not use the `regexp` package of the standard library, has
no cgo and no dependencies outside the standard library.

**Not released.** Both flavours compile and match, including back-references, but nothing has been tagged, the
engine is not yet connected to the libraries it is written for, and the API may still change. This page is kept in the layout it will have, so that it
can be filled in stage by stage.

There is no comparison table yet. Nothing has been measured, and a number without a public input and a described
method does not go into this page. The table arrives with the first release
([How the comparison was measured](#how-the-comparison-was-measured)).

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
| Expressions without back-references | matched without backtracking, in time linear in the length of the input |
| Expressions with back-references | matched by backtracking under a step budget given by the caller; running out of budget is an error with a fixed code, never a hang |
| Limits | pattern length, nesting and program size, each with a fixed error code |
| Not planned for v0.1.0 | look-ahead and look-behind, named groups, POSIX classes, matching on bytes, replacing and splitting, a Perl or RE2 flavour |

Where it will be weaker: Go's `regexp` is mature and fast, and the first release has no deterministic automaton
and no literal prefilters, so on part of the patterns it will be slower. Until the family has its own Unicode
tables, the character categories still come from the `unicode` package of Go and follow its version.

## Contents

| Path | What |
|---|---|
| `regex/` | the public package |
| `internal/` | the flavour parser, Unicode tables, and the core: character sets, expression tree, compiler, matcher; project-wide tests |
| `tools/` | separate modules: `fetch` downloads and verifies the test data of `testdata/sources.json`, `gentables` generates the Unicode block and XML name tables |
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

Stage 3 of 5 (2026-12-14), not released. The XPath 3.1 and XSD 1.0 flavours compile to one program. An
expression without back-references is matched without backtracking; one with a back-reference is matched by
backtracking under a budget of steps, and answers with the error `budget` when the budget runs out. All 1,002
test cases of the W3C test set `fn/matches.re.xml` that apply to XPath 3.1 pass on the engine alone. The core is
tested against Go's `regexp` on random expression trees ([docs/differences.md](docs/differences.md) lists where
the two differ on purpose), and the two ways of matching against each other and against a small reference
interpreter. Not done yet: connecting the engine to `goxpath3go` and `goxsdgo`, the comparison of speed, and the
release fuzzing. Fuzzing campaigns and corpus runs are recorded in the [test log](docs/test-log.md). The plan is
in [docs/roadmap.md](docs/roadmap.md).

## The test corpus

The files by other authors are not stored here: `testdata/sources.json` pins each by address and SHA-256, and
`go -C tools/fetch run . -root ../..` downloads and verifies them ([testdata/README.md](testdata/README.md)).
Today that is the test set `fn/matches.re.xml` of the W3C QT3 test suite, which the tests run on the engine
without an XPath processor, and the Unicode and XML files the tables are generated from. Tests moved from
`goxpath3go` and `goxsdgo` and the differential test against Go's `regexp` need no fetched data. Planned: four
more QT3 test sets and the regular expression groups of the W3C XML Schema test suite, through the two
libraries that will use the engine.

## How the comparison was measured

Nothing has been measured. The comparison with Go's `regexp` and other engines written in Go comes with the first
release, with the input, the tool and the method in the repository (`docs/methodology.md`).

## Documentation

- [Scope and release criteria](docs/adr/0001-scope-and-acceptance.md) (in Polish, as all decision records)
- [Plan](docs/roadmap.md) (in Polish)
- [Provenance](docs/provenance.md): what the code is written from and what we do not read
- [Differences from Go's regexp](docs/differences.md)
- [Error codes](docs/errors.md)
- [Test log](docs/test-log.md)
- [Changelog](docs/CHANGELOG.md)

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
