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
  - M. De Wulf, L. Doyen, T. A. Henzinger, J.-F. Raskin, "Antichains: A New Algorithm for Checking
    Universality of Finite Automata", CAV 2006: the idea that a state whose future is contained in the future
    of another state need not be kept. Used for threads that differ only in a counter (ADR 0006).
  - L. Turoňová, L. Holík, O. Lengál, O. Saarikivi, M. Veanes, T. Vojnar, "Regex Matching with Counting-Set
    Automata", OOPSLA 2020: the idea that one thread can carry a set of counter values kept as a queue with a
    shared offset. Used for loops whose body is one character (ADR 0006). The construction in the code was
    worked out from the semantics of our own counter loops; the articles were not open while it was written,
    and the code that accompanies the second one was never read.
  - A. Brüggemann-Klein, D. Wood, "One-Unambiguous Regular Languages", Information and Computation 142 (1998), and
    the Unique Particle Attribution rule of XML Schema Part 1: the notion of an expression in which the next
    character alone decides how to go on. Used to find positions with one thread (ADR 0008). The table and the
    way positions are recorded were worked out from our own program model; no text was open while writing it.
  - J. E. Hopcroft, R. Motwani, J. D. Ullman, *Introduction to Automata Theory, Languages, and Computation*,
    sections 2.3 and 4.2 (the subset construction; closure of regular languages under reversal): an automaton
    that reads the input backwards over the edges of the program reversed. Used to mark where matches start
    and which threads can still reach a match (ADR 0010, ADR 0011). How anchors are checked when reading
    backwards and how threads are dropped were worked out from the definitions in F&O 3.1 5.6.2 and from our
    own program model; no text was open while writing it.

Pinned for stage 2 (2026-12-14): the texts above in the editions named; the files that tables are generated
from and the test sets, each with its address and SHA-256, are in `testdata/sources.json` (Unicode Character
Database 15.0.0 and 17.0.0 `Blocks.txt`, Unicode 3.1 `Blocks-4.txt`, XML 1.0 Second Edition of 6 October 2000, and the W3C
QT3 test suite at commit `201a6e466940cdfc727f4babfedcde5332b9f578`).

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

The comparison tool `tools/bench` runs four of them as published modules (`grafana/regexp`, `coregx/coregex`,
`wasilibs/go-re2`, `dlclark/regexp2`), through their documented API only. They are dependencies of that tool, a
separate module, and never of the library.

The Go standard library is a public source that we use as a dependency; its code is not transcribed. The library
code of this module does not import `regexp` at all (`TestLibraryImports`).

## Our own code moved here

Code from other go\*go repositories by the same author. Each move gets a row.

| Date | From | Commit | What | Where |
|---|---|---|---|---|
| 2026-12-14 | `gozipgo`, `internal/project/requirements_test.go` | working tree of 2026-12-14 | the idea and the rules of the requirements coverage test; rewritten here without `regexp` | `internal/project/project_test.go` |
| 2026-12-14 | `goxpath3go`, `internal/xregex/rangeset.go` (there from `goxsdgo`) | `c325490` | sets of characters as sorted ranges: normalization, union, intersection, inversion, subtraction, membership. Renamed and exported; the parts that depend on XML characters and on the `unicode` package stay behind for stage 2 | `internal/charset` |
| 2026-12-14 | `goxpath3go`, `internal/xregex/xregex.go` and its tests | `c325490` | the parser of the XPath 3.1 flavour: flags, anchors, groups, back-reference checks, character class expressions, case variants. Changed to build a tree instead of a pattern for Go's `regexp` | `internal/parse`, `regex/regex_test.go` |
| 2026-12-14 | `goxsdgo`, `internal/regex/regex.go` and its tests | `7c25128` | the rules of the XSD 1.0 flavour (no anchors, groups do not capture, a hyphen in a class, block names of Unicode 3.1, surrogate blocks as empty sets, name characters of the Second Edition) merged into the same parser | `internal/parse`, `regex/regex_test.go` |
| 2026-12-14 | `goxpath3go`, `internal/xregex/gentables.go`; `goxsdgo`, `internal/regex` generator | `c325490`, `7c25128` | the generators of the block and name character tables, joined into one tool that reads fetched, checksummed files | `tools/gentables`, `internal/unitab/blocks.go`, `xml10.go` |
| 2026-12-14 | `goxmlgo`, `xmlchars/xmlchars.go` | `0648973` | the name character ranges of XML 1.0 Fifth Edition (productions 4 and 4a) | `internal/unitab/unitab.go` |

## What the core is written from

The matching core (`internal/prog`, `internal/exec`, stage 1) is our own design, written without reading any
implementation or any article that contains one:

- the semantics of matching (which alternative wins, greedy and reluctant quantifiers, the last match of a
  group, successive matches, multi-line anchors) from XPath and XQuery Functions and Operators 3.1
  (https://www.w3.org/TR/xpath-functions-31/, W3C Recommendation of 21 March 2017), sections 5.6.1 to 5.6.6,
  read on 2026-12-14;
- the method (a nondeterministic automaton whose threads all advance through the input together, one character
  at a time, so that no state is visited twice at one position) is the simulation described by K. Thompson,
  "Regular Expression Search Algorithm", Communications of the ACM 11(6), 1968, known to us as textbook material;
  keeping the threads in order of priority and carrying group positions and loop counters in the state of a
  thread is worked out here (ADR 0002 gives the reasoning for counters and empty iterations);
- the rule that an empty match touching the end of the previous match is skipped in successive matching is
  taken from the documentation of Go's `regexp` package (its behaviour as a black box), so that the two can be
  compared.

## What the flavour parsers are written from

`internal/parse` is one parser for both flavours, moved from the two translators named in the table above and
changed to build the expression tree of the core instead of a pattern for Go's `regexp`. Those translators were
written in their projects from XML Schema Part 2, appendix F, and from Functions and Operators 3.1, sections
5.6.1 and 5.6.2. The tests of both were moved with them (`regex/regex_test.go`).

## Data by other authors

- `internal/unitab/blocks.go` and the block table in `xml10.go`: generated by `tools/gentables` from
  `Blocks.txt` of Unicode 15.0.0 and 17.0.0 and `Blocks-4.txt` of Unicode 3.1 (Unicode License);
- the name character tables in `internal/unitab`: the ranges of XML 1.0 Second Edition, appendix B (generated
  by `tools/gentables` from the text of the Recommendation) and of the Fifth Edition, productions 4 and 4a (W3C
  Document License).

The generated tables were compared with the tables of `goxpath3go` and `goxsdgo` on 2026-12-14 and are equal.
`NOTICE` lists the same material; the test sets are fetched and not stored (`testdata/README.md`).
