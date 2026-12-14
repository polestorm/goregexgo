# Error codes

Every error of the library will be a `*regex.Error` with a fixed code and the position in the pattern. Messages
are in English and may change between versions; the contract is the code, so a caller can translate or classify
errors by it. A code, once released, keeps its meaning and is not removed.

The public error type does not exist yet. The core already has these codes; they become codes of
`*regex.Error` when the public API arrives (stage 2), together with the codes for the syntax of each flavour
and the test that compares this file with the source. Until a release, the list may change.

| Code | When | Raised by |
|---|---|---|
| `too-large` | compiling: the program would exceed the limit on instructions, or large quantifiers are nested more than four levels deep | `internal/prog` |
| `too-deep` | compiling: the expression is nested deeper than the limit | `internal/prog` |
| `back-reference` | compiling: the expression has a back-reference; temporary, until the backtracking track of stage 3 | `internal/prog` |
| `invalid-tree` | compiling: the expression tree breaks a rule of the core; a defect of a flavour parser, not of the pattern | `internal/prog` |
| `budget` | matching: more states at one input position than the limit, or more steps than the budget given by the caller | `internal/exec` |
