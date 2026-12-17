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

## Before v0.2.0

### Fuzzing campaigns

First candidate, `f945948`, one fuzzer per job:

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `f945948` | M6 (darwin/arm64, Apple M6) | 2026-12-15 20:46 – 2026-12-16 00:46 | 4 h | 6 | 24 (4 h × 6) | 1,195,145,728 | 2,625 | none |
| `regex:FuzzCompileMatch` | `f945948` | P16 (linux/amd64, i9-13980HX) | 2026-12-15 20:46 – 23:46 | 3 h | 16 | 24 (3 h × 16 × 8/16: only the 8 fast cores count) | 2,031,828,612 | 2,900 | none |
| `internal/exec:FuzzTracks` | `f945948` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | 2026-12-15 20:46 – 2026-12-16 01:34 | 4 h 48 min | 10 | 24 (4 h 48 min × 10 × 5/10: only 5 cores count) | 1,283,561,372 | 2,065 | none |
| `internal/parse:FuzzParse` | `f945948` | pgx2 (linux/arm64, GB10) | 2026-12-15 21:52 – 2026-12-16 00:16 | 2 h 24 min | 18 | 24 (2 h 24 min × 18 × 10/18: only the 10 fast cores count) | 7,747,441,494 | 959 | none |

Second candidate, `95b75b2` (the single thread covers anchors), one fuzzer per job:

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `95b75b2` | P16 (linux/amd64, i9-13980HX) | 2026-12-15 23:46 – 2026-12-16 01:40 | 1 h 54 min of 3 h | 16 | 15.2 (1 h 54 min × 16 × 8/16) | 479,191,030 | 2,700 | stopped by one input that took more than 10 s, see below |
| `regex:FuzzCompileMatch` | `95b75b2` | M6 (darwin/arm64, Apple M6) | 2026-12-16 00:46 – 04:46 | 4 h | 6 | 24 (4 h × 6) | 2,754,276,960 | 2,941 | none |
| `internal/exec:FuzzTracks` | `95b75b2` | E16 (linux/amd64, Core Ultra 7 155H, WSL2) | 2026-12-16 01:34 – 06:22 | 4 h 48 min | 10 | 24 (4 h 48 min × 10 × 5/10) | 1,200,447,714 | 2,022 | none |
| `internal/parse:FuzzParse` | `95b75b2` | P16 (linux/amd64, i9-13980HX) | 2026-12-16 01:40 – 04:40 | 3 h | 16 | 24 (3 h × 16 × 8/16) | 4,172,490,295 | 932 | none |

All binaries were built with coverage instrumentation, with Go 1.26.6; every job ran alone on its station.

The stopped `FuzzMatch`: the fuzzer gives up on an input that takes more than 10 s ("deadlocked!"). The input is
an expression with three nested counters on a text of 64 bytes. It is not a hang of the library: one call takes
6 to 80 ms on an Apple M4 and the step counts are the same in v0.1.0, `f945948` and `95b75b2`. One execution of
the fuzzer makes several dozen such calls, some on the text repeated three times, and with instrumentation and
16 processes on P16 they took 9 to 11 s together. The test now leaves out expressions that need more than 131,072
steps for the first search and gives the calls on the repeated text a budget of as many (1.9 s for this input
under the same load). The input is a seed in `internal/exec/testdata/fuzz/FuzzMatch`. The library code does not
change; `FuzzMatch` has to be run again for its full time.

`FuzzMatch` again, on `2616f5e` (the bounded check; library code as in `95b75b2`):

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `2616f5e` | P16 (linux/amd64, i9-13980HX) | 2026-12-16 08:10 – 11:10 | 3 h | 16 | 24 (3 h × 16 × 8/16) | 753,329,596 | 2,759 | none |

Built with coverage instrumentation, with Go 1.26.6; the job ran alone on its station. No failing input was
written, so no seed came back to the repository; the fuzz caches of this job and of the eight jobs above were
removed (2026-12-16). With it, the library code of `95b75b2` has 24 core-hours of each of its four fuzzers and no
finding.

## v0.2.0 (2026-12-16)

Library code of commit `95b75b2`; the tag `v0.2.0` is on the commit that adds this entry. The later commits
change tests and documents: `2616f5e` bounds the work of the `FuzzMatch` check and adds a seed.

### Fuzzing

The campaigns are the rows above ("Before v0.2.0"). On the library code of the release: four fuzzers, 24
core-hours each, 96 core-hours (`FuzzCompileMatch`, `FuzzTracks`, `FuzzParse` on `95b75b2`, `FuzzMatch` on
`2616f5e`), 8,880,544,565 executions, the longest run 4 hours 48 minutes of wall-clock time, no finding. With the
campaign on `f945948` and the interrupted `FuzzMatch` on `95b75b2`: 207.2 core-hours, no finding in the library.
Stations: P16, E16 (linux/amd64), pgx2 (linux/arm64), M6 (darwin/arm64). All binaries were built with coverage
instrumentation, with Go 1.26.6.

### Test corpora

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|
| 2026-12-16 | `2616f5e` | `fn/matches.re.xml` of the W3C QT3 test suite (qt3tests `201a6e4`), on the engine alone | 1,002 of the 1,002 test cases that apply to XPath 3.1 pass | `go -C tools/fetch run . -root ../..`, then `go test ./regex -run TestQT3MatchesRE -v` |

## Before v0.3.0

### Fuzzing campaigns

Candidate `dd5ee30` (ADR 0010 and 0011: `FindAll` reads the input backwards first and is linear), one fuzzer per
job:

| Fuzzer | Commit | Station | From – to | Wall clock | Processes | Core-hours | Executions | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|---|
| `internal/exec:FuzzMatch` | `dd5ee30` | P16 (linux/amd64, i9-13980HX) | 2026-12-16 21:54 – 2026-12-17 00:54 | 3 h | 16 | 24 (3 h × 16 × 8/16: only the 8 fast cores count) | 685,868,208 | 2,757 | none |
| `internal/exec:FuzzTracks` | `dd5ee30` | pgx1 (linux/arm64, GB10) | 2026-12-16 22:07 – 2026-12-17 00:31 | 2 h 24 min | 18 | 24 (2 h 24 min × 18 × 10/18: only the 10 fast cores count) | 2,777,732,653 | 2,152 | none |
| `regex:FuzzCompileMatch` | `dd5ee30` | pgx2 (linux/arm64, GB10) | 2026-12-16 21:55 – 2026-12-17 00:19 | 2 h 24 min | 18 | 24 (2 h 24 min × 18 × 10/18) | 3,518,708,850 | 3,090 | none |
| `internal/parse:FuzzParse` | `dd5ee30` | M6 (darwin/arm64, Apple M6) | 2026-12-16 22:38 – 2026-12-17 02:39 | 4 h | 6 | 24 (4 h × 6) | 5,438,403,356 | 974 | none |

Built with coverage instrumentation (each log starts with "gathering baseline coverage"), with Go 1.26.6; each
job ran alone on its station. In total 96 core-hours, 12,420,713,067 executions, the longest run 4 hours of
wall-clock time, no finding. No failing input was written, so no seed came back to the repository; the fuzz
caches of the four jobs were removed (2026-12-17).

## v0.3.0 (2026-12-17)

Library code of commit `dd5ee30`; the tag `v0.3.0` is on the commit that adds this entry. The later commits
change documents only.

### Fuzzing

The campaign is the table above ("Before v0.3.0"): four fuzzers on `dd5ee30`, 24 core-hours each, 96
core-hours, 12,420,713,067 executions, the longest run 4 hours of wall-clock time, no finding. Stations: P16
(linux/amd64), pgx1 and pgx2 (linux/arm64), M6 (darwin/arm64). All binaries were built with coverage
instrumentation, with Go 1.26.6.

### Test corpora

| Date | Commit | Corpus | Result | Raw result |
|---|---|---|---|---|
| 2026-12-17 | `0652eac` | `fn/matches.re.xml` of the W3C QT3 test suite (qt3tests `201a6e4`), on the engine alone | 1,002 of the 1,002 test cases that apply to XPath 3.1 pass | `go -C tools/fetch run . -root ../..`, then `go test ./regex -run TestQT3MatchesRE -v` |
