# Error codes

Every error of the library is a `*regex.Error` with a fixed code. A syntax error also carries the byte offset in
the pattern. Messages are in English and may change between versions; the contract is the code, so a caller can
translate or classify errors by it. A code, once released, keeps its meaning and is not removed. Nothing has
been released yet, so until then the list may still change.

| Code | Constant | When | Returned by |
|---|---|---|---|
| `syntax` | `CodeSyntax` | the text is not a regular expression of the chosen flavour, or is not valid UTF-8 | `CompileXPath`, `CompileXSD` |
| `too-large` | `CodeTooLarge` | the pattern is longer than the limit, a quantifier exceeds 2147483647, the program would exceed the limit on instructions, or too many large quantifiers or repetitions of parts that can match the empty string are nested in each other (more than eight; more than 255 in an expression with a back-reference) | `CompileXPath`, `CompileXSD` |
| `too-deep` | `CodeTooDeep` | groups are nested deeper than the limit | `CompileXPath`, `CompileXSD` |
| `budget` | `CodeBudget` | matching this input needs more states at one position than the limit, more steps than the budget (for an expression with a back-reference: 16,777,216 by default), or more backtracking memory than the limit; the answer is unknown | `MatchString`, `FindAll`, `MatchesEmpty` |
| `internal` | `CodeInternal` | a defect of the library (a flavour parser produced a tree the core rejects); never expected | `CompileXPath`, `CompileXSD` |

For a processor of XPath: `syntax`, `too-large` and `too-deep` are `err:FORX0002`; a string of flags that
`ParseFlags` does not accept is `err:FORX0001`. `budget` has no code in the specification; it is a limit of the
implementation.

The default limits are in [ADR 0003](adr/0003-limits.md) (in Polish).
