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
