# Test log

For every release: its date and commit, every fuzzing campaign on its code and every run of the test corpora.
Entries are appended, never corrected; a later finding about an earlier entry is a new entry that points back.
The dated measurements are in [docs/testing.md](testing.md).

How fuzzing time is counted: in core-hours, per fuzzer (wall-clock time of the fuzzer times the number of
processes it ran with, on a station where every process has a core of its own), with the station, the number of
processes and the wall-clock time given for every campaign. Only binaries built with coverage instrumentation
count.

No release, no fuzzing campaign and no corpus run yet (2026-12-14).
