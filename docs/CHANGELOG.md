# Changelog

Versions follow semantic versioning. In 0.x the API may grow; an incompatible change needs a decision record in
`docs/adr/`. Release tags are signed from the first release on.

## Unreleased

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
