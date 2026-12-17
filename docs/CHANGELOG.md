# Changelog

Versions follow semantic versioning. In 0.x the API may grow; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first release on.

## Unreleased

Nothing yet.

## v0.3.0 (2026-12-17)

`FindAll` in linear time. Answers, positions of matches and groups are the same as in v0.2.0, and so is the
exported API (`api/regex.txt`); the number of steps reported by `FindAllSteps` changes for expressions in which
more than one thread can be alive at once. The tag is signed.

The library code is that of commit `dd5ee30`; the later commits change documents. The four fuzzers ran for 96
core-hours on that code with coverage guidance and without a finding (`docs/test-log.md`). The comparison with
five other engines in the README is measured on that code. The test workflow passes with Go 1.26 and Go 1.27
on Linux, macOS and Windows.

- 2026-12-16: `FindAll` for an expression in which more than one thread can be alive at once (for example `([a-z]+)e `)
  first reads the input backwards with an automaton that knows, at every position, from which places of the
  expression a match can still be reached. It marks where matches start and finds the positions of groups only
  from those places, dropping every thread that cannot reach a match (ADR 0010, ADR 0011). `FindAll` is now
  linear in the length of the input also for expressions such as `a.*b|a`, which used to read the rest of the
  input again for every match: on 1,000 letters `a` 15,003 steps instead of 1.5 million. Used for inputs up to
  1 MiB; the memory this needs is at most 4 MiB and usually 2 MiB. Results are unchanged; the number of steps
  that `FindAllSteps` reports changes for these expressions.

## v0.2.0 (2026-12-16)

Speed. Answers, positions of matches and groups are the same as in v0.1.0, and so is the exported API
(`api/regex.txt`); the number of steps reported by `MatchStringSteps` and `FindAllSteps` is lower for many
expressions. One fix: U+FFFD written in an expression and input that is not valid UTF-8 (below). The tag is
signed.

The library code is that of commit `95b75b2`; the later commits change tests and documents. The four fuzzers
ran for 96 core-hours on that code with coverage guidance and without a finding in the library, and for 207
core-hours counting the campaigns on `f945948` and an interrupted run (`docs/test-log.md`). The comparison with
five other engines in the README is measured on that code. The test workflow passes with Go 1.26 and Go 1.27
on Linux, macOS and Windows.

The entries below are the history of this release, oldest first.

- 2026-12-15: required strings in place of required characters (ADR 0007). The compiler now keeps up
  to three strings that occur in every match, each a run of adjacent literal characters of the expression
  (`.org` in `[a-z]+@[a-z]+\.org`), and a search in a text without one of them answers without reading the
  text character by character. Answers are unchanged; the number of steps is lower where the characters were
  present but not next to each other.
- 2026-12-15: the automaton behind `MatchString` numbers its states by the offset of their row in the
  transition table, so the matching loop adds and reads where it used to multiply (ADR 0007). Same answers and
  step counts; long values validate about 30% faster, short ones up to 8%, searches that read the whole text
  between 4 and 33% faster.
- 2026-12-15: `FindAll` follows a single thread for an expression in which at most one instruction can take the
  next character, such as `[a-z0-9]+` or `(\d{4})-(\d{2})-(\d{2})` (ADR 0008). Same matches and
  groups; fewer steps are reported. The three `findall` workloads of v0.1.0 take between a fifth and two fifths of the
  time of v0.1.0.
- 2026-12-15: the single thread of ADR 0008 also covers expressions with anchors, such as `^(.+)$` with the flag
  `m`, which takes about a fifteenth of the time. Same matches and groups; fewer steps are reported.
- 2026-12-15: compiling an expression and using it a few times takes between 14 and 71% less time than in v0.1.0
  (ADR 0009): fewer allocations in the parser, the compiler and the automaton. Same results and steps.
- 2026-12-15: fixed: U+FFFD written in an expression matches a byte of the input that is not valid UTF-8, but
  not when it was part of a string the search looks for first, so the answer could depend on the length of the
  input. Present in v0.1.0; valid UTF-8 input was never affected.
- 2026-12-15: `tools/bench` has two more `findall` workloads, `words ending in e` and `lines`, which the single
  thread of ADR 0008 did not cover; in the result recorded at `f945948` goregexgo is slower than `regexp` on both
  (1.3 and 5.7 times). The second is faster since the extension to anchors.
- 2026-12-15: `tools/bench` has two more search workloads, where the required strings are in the text and a
  match is not. The comparison is measured again at `95b75b2` (`docs/bench/2026-12-15-95b75b2.tsv`); the README
  table and its list of weaker points follow it.

## v0.1.0 (2026-12-15)

The first release: the regular expressions of XPath 3.1 and of XML Schema 1.0, compiled to one program and
matched without backtracking unless the expression has a back-reference. The public package is `regex`; its
exported API is recorded in `api/regex.txt`. The tag is signed.

The library code is that of commit `a5f6397`; the later commits add tests and documents, and a block table for
Go 1.27 behind a build constraint (a program built with Go 1.26 is byte for byte the same). The four fuzzers
ran for 96 core-hours on that code with coverage guidance and without a finding, and for 432 core-hours counting
the campaigns on its earlier commits (`docs/test-log.md`). The test workflow passes with Go 1.26 and Go 1.27 on
Linux, macOS and Windows. Known limits and the places where other engines are faster are in the README.

The entries below are the history of this release, oldest first.

- 2026-12-14: project skeleton (stage 0): scope and release criteria (ADR 0001), requirements with a coverage
  test, checks that the library imports neither `regexp` nor anything outside the standard library. No engine yet.
- 2026-12-14: the matching core without back-references (stage 1, internal packages, no public API yet):
  expression tree, compiler, matching without backtracking with groups, anchors and counted repetition up to
  2147483647 that is not expanded into copies; limits with fixed error codes; differential test and fuzzer
  against Go's `regexp`.
- 2026-12-14: the two flavours and the public package (stage 2): `regex.CompileXPath` (XPath 3.1 syntax and the
  flags s, m, i, x, q) and `regex.CompileXSD` (XML Schema 1.0, whole-input matching, name characters of XML 1.0
  Second or Fifth Edition), `MatchString`, `FindAll` with group positions, `Groups`, `Parent`, `MatchesEmpty`,
  `WithLimits`, errors as `*regex.Error` with fixed codes. Unicode tables behind `internal/unitab`. The W3C QT3
  test set `fn/matches.re.xml` runs on the engine alone: 984 of the 1,002 applicable cases pass, the other 18
  need back-references, which are parsed and checked but not matched yet (`back-reference` error).
- 2026-12-14: back-references (stage 3, ADR 0004). An expression with a back-reference is matched by
  backtracking under a budget of steps (16,777,216 for one call by default, `Limits.MaxSteps`) and a limit on
  backtracking memory; `Regexp.Backtracks` tells which way an expression is matched. The temporary error code
  `back-reference` is gone. All 1,002 applicable cases of `fn/matches.re.xml` pass.
- 2026-12-14: changed behaviour of repetitions whose body can match the empty string (`(a*)*`, `(?:^|a)+`): the
  rules for empty iterations are now applied exactly, and identically with and without backtracking. A
  comparison of the two ways of matching found rare cases in which the matcher of stage 1 chose a different
  match. Such repetitions now count towards the nesting limit, which is eight instead of four.
- 2026-12-14: `MatchStringSteps` and `FindAllSteps` take a budget of steps for one call and report the steps
  used, so that a caller with a budget of its own can bound and account for matching. An exact comparison of a
  back-reference now costs one step for every 16 bytes instead of one for every character. Both come from
  connecting the engine to `goxpath3go`.
- 2026-12-14: matching without backtracking has a default budget of steps too: 67,108,864 plus 32 for every
  byte of the input. An expression that keeps thousands of states alive at every position now ends with the
  error `budget` after about two seconds instead of running for much longer.
- 2026-12-14: groups may be nested 1,000 deep (was 500), the limit `goxsdgo` has had so far. The compiler's
  own limit on the depth of the tree was too low for that and is raised with it.
- 2026-12-14: speed (ADR 0005). `MatchString` answers from a table of transitions built while matching, for
  every expression without counters above 256; counted repetition is copied up to 2,048 instructions (was 64),
  so it uses that table too; searching skips to the first position where a match can start; matching with
  positions no longer allocates for every thread and every match. The number of steps a call reports no longer
  measures time: a transition costs the same steps whether it was computed or found in the table.
- 2026-12-14: `tools/bench` compares the engine with Go's `regexp`; the method is in `docs/methodology.md` and
  the first recorded result in `docs/bench/`.
- 2026-12-14: `tools/bench` also measures `grafana/regexp`, `coregex`, `go-re2` and `regexp2`
  (`docs/bench/2026-12-14-candidates.tsv`); the README table compares all five.
- 2026-12-14: required characters and large counters (ADR 0006). Searching a text that lacks a character every
  match must contain answers at once, one step for every byte. `MatchString` with a counted repetition too
  large to copy no longer multiplies states by the values of the counter when the repetition has a range
  (`.{0,65535}`, `([^a]{0,1200}){0,70}`) or a body of one character (`x{3000}`): such expressions used to end
  with the error `budget` on long inputs and now answer in linear time. The numbers of steps of these calls
  change. Matching with positions (`FindAll`) is unchanged.
- 2026-12-14: the comparison is measured again at `a4728be` (`docs/bench/2026-12-14-a4728be.tsv`).
- 2026-12-14: for an expression with counters, matching with positions first asks whether there is a match at
  all; `FindAll` on an input without a match no longer runs into the limit of states. The table of visited
  counter states probes on a short hash, which makes matching with counters about a third faster.
- 2026-12-15: ADR 0006 accepted. The release candidate `a5f6397` was fuzzed for 24 core-hours with each of the
  four fuzzers, no finding (test log).
- 2026-12-15: tests only, no change of the library: the public API is recorded in `api/regex.txt` and compared
  with the code; the error catalogue `docs/errors.md` is checked against the constants; every exported
  identifier must have a documentation comment; a digest of the results of a fixed set of expressions and
  inputs is checked on every platform and with several goroutines. A test of `internal/prog` no longer fails
  to compile on 32-bit platforms.
- 2026-12-15: the comparison table of the README has a column for goregexgo and shows the time of each engine
  as a multiple of the time of goregexgo; `tools/bench -summary` prints that number. Same recorded result.
- 2026-12-15: the repository is public and the test workflow runs. Its first run found two things, neither in
  the matching code: the block table behind `\p{IsX}` existed only for Unicode 15.0.0, so the tests failed with
  Go 1.27, whose `unicode` package follows Unicode 17.0.0; and a test read `go.mod` with Windows line endings.
  There is now one block table for each Unicode version of the supported Go releases, chosen by a build
  constraint (`blocks.go` for Go 1.26, `blocks_go127.go` for Go 1.27 and later), and text files are checked
  out with LF on every system. A program built with Go 1.26 is byte for byte the same as before the change.
- 2026-12-15: the comparison is measured again on the code of the release (`docs/bench/2026-12-15-0cb6e9e.tsv`)
  and the README table and its list of weaker points follow it. The ratios moved by a few percent; no row
  changed its winner.
