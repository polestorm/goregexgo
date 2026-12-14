# Code provenance

`goregexgo` is written from specifications and public literature. This file says what we write from, what we do
not read, and which code of our own was moved here.

## Sources we write from

- XML Schema Part 2: Datatypes Second Edition (W3C Recommendation, 28 October 2004), appendix F, Regular
  Expressions;
- W3C XML Schema Definition Language (XSD) 1.1 Part 2: Datatypes (W3C Recommendation, 5 April 2012), appendix G;
- XPath and XQuery Functions and Operators 3.1 (W3C Recommendation, 21 March 2017), section 5.6;
- Extensible Markup Language (XML) 1.0, Second and Fifth Edition, for the name characters behind `\i` and `\c`;
- Unicode Technical Standard #18, Unicode Regular Expressions, and the data files of the Unicode Character
  Database;
- scientific publications on automata and regular expression matching, each cited here when it is first used.

Versions, addresses and checksums of the texts are pinned in this file when the stage that implements them
starts.

**Articles that describe a particular implementation and contain its code** (for example the series of articles
about RE2) are not read. Decision of the owner, 2026-12-14 (ADR 0001, point 13).

## Implementations we do not read

Their source code is not read and not copied. They may be run as black boxes, as oracles in tests.

- the `regexp` and `regexp/syntax` packages of the Go standard library, and RE2;
- PCRE and PCRE2, Oniguruma;
- the regular expression engines of Java, .NET, Rust, Python, Perl, JavaScript engines;
- `dlclark/regexp2` and other regular expression packages written in Go;
- the regular expression code of XPath, XQuery, XSLT and XSD processors (Saxon, BaseX, eXist, Xerces, libxml2 and
  the rest of the list in the provenance file of `goxpath3go`).

The Go standard library is a public source that we use as a dependency; its code is not transcribed. The library
code of this module does not import `regexp` at all (`TestLibraryImports`).

## Our own code moved here

Code from other go\*go repositories by the same author. Each move gets a row.

| Date | From | Commit | What | Where |
|---|---|---|---|---|
| 2026-12-14 | `gozipgo`, `internal/project/requirements_test.go` | working tree of 2026-12-14 | the idea and the rules of the requirements coverage test; rewritten here without `regexp` | `internal/project/project_test.go` |

Planned moves (stage 2): the XPath flavour parser, flags, range sets, case variants and the Unicode block table
with its generator from `goxpath3go/internal/xregex`; the XSD 1.0 parser and the `\i`, `\c` tables from
`goxsdgo/internal/regex`.

## Data by other authors

None in the repository yet. `NOTICE` lists each one when it arrives.
