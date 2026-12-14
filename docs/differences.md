# Differences from Go's regexp

The core of goregexgo is tested against the `regexp` package of the Go standard library on the syntax both
understand (`TestDifferential` and `FuzzMatch` in `internal/exec`). The results are the same except for the
cases below; in each of them the difference is intended.

| | goregexgo | Go's `regexp` | Why |
|---|---|---|---|
| Start-of-line anchor after a newline that is the last character of the input | does not match | `(?m)^` matches | XPath and XQuery Functions and Operators 3.1, section 5.6.2, flag `m` |
| A loop whose body can match the empty string: positions of the groups inside it, and the choice between matches that differ only in such iterations | an optional iteration that consumes nothing is not performed; a required one may be empty (ADR 0002) | its own rules, which have changed between Go releases | F&O 3.1, section 5.6.1.3, leaves this to the implementation. Whether there is a match is the same in both, and the tests compare that |
| Counted repetition above 1000, for example `a{5000}` | supported up to 2147483647 | rejected when the pattern is compiled | ADR 0002 |
| A pattern whose counters need more states at one input position than the limit | error `budget` while matching | such patterns are rejected when compiled, by the limit on program size | ADR 0002, point 3 |

Dated 2026-12-14, for the code of stage 1 (no flavour parsers yet: the comparison is made on expression trees
printed in the syntax of `regexp`).
