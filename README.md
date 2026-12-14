# goregexgo

A regular expression engine in pure Go for the regular expressions of XPath 3.1 and XML Schema, written from the
W3C recommendations and the Unicode standards. It does not use the `regexp` package of the standard library, has
no cgo and no dependencies outside the standard library.

**There is nothing to use yet.** The repository holds the plan, the requirements and the project skeleton; the
engine is not written. This page is kept in the layout it will have, so that it can be filled in stage by stage.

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
| `regex/` | the public package (empty so far) |
| `internal/` | the core: character sets, expression tree, compiler, matcher; project-wide tests |
| `requirements/` | the requirements, each with an identifier that tests refer to |
| `docs/adr/` | decisions; `0001` is the scope and the criteria of the first release |
| `docs/` | plan, provenance, error codes, test log, changelog |

## Usage

No API yet. The shape it will take is in
[docs/adr/0001-scope-and-acceptance.md](docs/adr/0001-scope-and-acceptance.md), point 9.

## Status

Stage 1 of 5 (2026-12-14): the matching core without back-references exists as internal packages and is
tested against Go's `regexp` on random expression trees; where the two differ on purpose is listed in
[docs/differences.md](docs/differences.md). There are no flavour parsers and no public API yet, so the
library cannot be used. No release, no fuzzing campaign, no corpus runs; the [test log](docs/test-log.md) is
empty. The plan is in [docs/roadmap.md](docs/roadmap.md).

## The test corpus

Planned, none of it in the repository yet: the regular expression test sets of the W3C QT3 test suite
(`fn/matches.re.xml` and four more, fetched by a pinned commit and checksum), the regular expression groups of the
W3C XML Schema test suite, and differential tests against Go's `regexp` on the syntax both understand.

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
