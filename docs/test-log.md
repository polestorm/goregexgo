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
