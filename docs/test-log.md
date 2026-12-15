# Test log

For every release: its date and commit, every fuzzing campaign on its code and every run of the test corpora.
Entries are appended, never corrected; a later finding about an earlier entry is a new entry that points back.
The dated measurements are in [docs/testing.md](testing.md).

How fuzzing time is counted: in core-hours, per fuzzer (wall-clock time of the fuzzer times the number of
processes it ran with, on a station where every process has a core of its own), with the station, the number of
processes and the wall-clock time given for every campaign. Only binaries built with coverage instrumentation
count.

No release, no fuzzing campaign and no corpus run yet (2026-12-14).

## Before the first release

### Fuzzing campaigns

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `f60c400` | P16 (linux/amd64, i9-13980HX) | 2026-12-14 15:09 – 18:09 | 3 h | 16 | 24 (3 h × 16 × 8/16: only the 8 fast cores count) | 1,377,109,675 | 1,744 | none |

The binary was built with coverage instrumentation (the log starts with "gathering baseline coverage"). No
failing input was written, so no seed came back to the repository; the station's fuzz cache was removed.

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/parse:FuzzParse` | `aca5ffe` | pgx2 (linux/arm64, GB10) | 2026-12-14 15:52 – 20:41 | 4 h 48 min | 9 of 18 | 24 (4.8 h × 9 × 10/18: only the 10 fast cores count) | 8,040,965,190 | 908 | none |
| `regex:FuzzCompileMatch` | `aca5ffe` | pgx2 (linux/arm64, GB10) | 2026-12-14 15:52 – 20:41 | 4 h 48 min | 9 of 18 | 24 (4.8 h × 9 × 10/18) | 5,516,852,138 | 1,369 | none |

Both fuzzers ran at the same time, 18 processes together. Both binaries were built with coverage
instrumentation. No failing input was written, so no seed came back to the repository; the station's fuzz cache
was removed (2026-12-14 21:05).

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `regex:FuzzCompileMatch` | `c380d13` | P16 (linux/amd64, i9-13980HX) | 2026-12-14 18:09 – 2026-12-15 03:09 | 9 h | 5 of 15 | 24 (9 h × 5 × 8/15: only the 8 fast cores count) | 2,664,469,276 | 1,616 | none |
| `internal/exec:FuzzMatch` | `c380d13` | P16 (linux/amd64, i9-13980HX) | 2026-12-14 18:09 – 2026-12-15 03:09 | 9 h | 5 of 15 | 24 (9 h × 5 × 8/15) | 1,230,724,350 | 1,719 | none |
| `internal/exec:FuzzTracks` | `c380d13` | P16 (linux/amd64, i9-13980HX) | 2026-12-14 18:09 – 2026-12-15 03:09 | 9 h | 5 of 15 | 24 (9 h × 5 × 8/15) | 2,328,672,105 | 987 | none |

The three fuzzers ran at the same time, 15 processes together. All binaries were built with coverage
instrumentation. No failing input was written, so no seed came back to the repository; the station's fuzz cache
was removed (2026-12-15).

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `regex:FuzzCompileMatch` | `1fd3de3` | pgx2 (linux/arm64, GB10) | 2026-12-14 20:41 – 2026-12-15 06:17 | 9 h 36 min | 4 of 16 | 24 (9.6 h × 4 × 10/16: only the 10 fast cores count) | 3,592,505,240 | 2,233 | none |
| `internal/exec:FuzzMatch` | `1fd3de3` | pgx2 (linux/arm64, GB10) | 2026-12-14 20:41 – 2026-12-15 06:17 | 9 h 36 min | 4 of 16 | 24 (9.6 h × 4 × 10/16) | 1,504,349,565 | 2,262 | none |
| `internal/exec:FuzzTracks` | `1fd3de3` | pgx2 (linux/arm64, GB10) | 2026-12-14 20:41 – 2026-12-15 06:17 | 9 h 36 min | 4 of 16 | 24 (9.6 h × 4 × 10/16) | 2,791,173,059 | 1,572 | none |
| `internal/parse:FuzzParse` | `1fd3de3` | pgx2 (linux/arm64, GB10) | 2026-12-14 20:41 – 2026-12-15 06:17 | 9 h 36 min | 4 of 16 | 24 (9.6 h × 4 × 10/16) | 7,002,714,118 | 879 | none |

The four fuzzers ran at the same time, 16 processes together. All binaries were built with coverage
instrumentation. No failing input was written, so no seed came back to the repository; the station's fuzz cache
was removed (2026-12-15).

Release candidate `a5f6397`, submitted one fuzzer per job so that idle stations could share the campaign:

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `a5f6397` | M6 (darwin/arm64, Apple M6) | 2026-12-14 23:55 – 2026-12-15 03:56 | 4 h | 6 | 24 (4 h × 6) | 1,430,603,531 | 2,432 | none |
| `internal/exec:FuzzTracks` | `a5f6397` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | 2026-12-14 23:56 – 2026-12-15 04:44 | 4 h 48 min | 10 | 24 (4.8 h × 10 × 5/10: at most 5 cores count) | 1,235,445,887 | 1,708 | none |
| `regex:FuzzCompileMatch` | `a5f6397` | M4 (darwin/arm64, MacBook Air M4) | 2026-12-14 23:56 – 2026-12-15 05:56 | 6 h | 4 | 24 (6 h × 4) | 2,025,547,634 | 2,526 | none |
| `internal/parse:FuzzParse` | `a5f6397` | M6 (darwin/arm64, Apple M6) | 2026-12-15 03:56 – 07:56 | 4 h | 6 | 24 (4 h × 6) | 5,673,748,001 | 901 | none |

Each job ran alone on its station. All binaries were built with coverage instrumentation. No failing input was
written, so no seed came back to the repository; the fuzz caches of the four jobs were removed (2026-12-15).
The only later commit, `fbc3aac`, changes documents and no library code.

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `a4728be` | P16 (linux/amd64, i9-13980HX) | 2026-12-15 03:09 – 15:09 | 12 h | 4 of 16 | 24 (12 h × 4 × 8/16: only the 8 fast cores count) | 775,254,087 | 2,382 | none |
| `regex:FuzzCompileMatch` | `a4728be` | P16 (linux/amd64, i9-13980HX) | 2026-12-15 03:09 – 15:09 | 12 h | 4 of 16 | 24 (12 h × 4 × 8/16) | 2,288,396,187 | 2,403 | none |
| `internal/exec:FuzzTracks` | `a4728be` | P16 (linux/amd64, i9-13980HX) | 2026-12-15 03:09 – 15:09 | 12 h | 4 of 16 | 24 (12 h × 4 × 8/16) | 2,024,095,046 | 1,759 | none |
| `internal/parse:FuzzParse` | `a4728be` | P16 (linux/amd64, i9-13980HX) | 2026-12-15 03:09 – 15:09 | 12 h | 4 of 16 | 24 (12 h × 4 × 8/16) | 4,150,964,050 | 873 | none |

The four fuzzers ran at the same time, 16 processes together. `a4728be` is the commit before the release
candidate `a5f6397`. All binaries were built with coverage instrumentation. No failing input was written, so
no seed came back to the repository; the station's fuzz cache was removed (2026-12-15 17:20).

## v0.1.0 (2026-12-15)

Library code of commit `a5f6397`; the tag `v0.1.0` is on the commit that adds this entry, which like the other
commits after `a5f6397` changes tests and documents (and adds a block table used only with Go 1.27 or later; a
program built with Go 1.26 has the same SHA-256 before and after).

### Fuzzing

The campaigns are the rows above ("Before the first release"). On the code of the release, `a5f6397`: four
fuzzers, 24 core-hours each, 96 core-hours, 10,365,345,053 executions, the longest run 6 hours of wall-clock
time, no finding. With the campaigns on the earlier commits (`f60c400`, `aca5ffe`, `c380d13`, `1fd3de3`,
`a4728be`): 432 core-hours, no finding. Stations: P16, E16 (linux/amd64), pgx2 (linux/arm64), M6, M4
(darwin/arm64). All binaries were built with coverage instrumentation, with Go 1.26.6.

### Test corpora

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|
| 2026-12-15 | `18cc612` | `fn/matches.re.xml` of the W3C QT3 test suite (qt3tests `201a6e4`), on the engine alone | 1,002 of the 1,002 test cases that apply to XPath 3.1 pass | `go -C tools/fetch run . -root ../..`, then `go test ./regex -run TestQT3MatchesRE -v` |
| 2026-12-15 | `18cc612` | the test workflow: Go 1.26 and Go 1.27.5 on Linux, macOS and Windows | all six jobs pass | workflow run 49531514543 |
