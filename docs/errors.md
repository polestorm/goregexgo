# Error codes

Every error of the library will be a `*regex.Error` with a fixed code and the position in the pattern. Messages
are in English and may change between versions; the contract is the code, so a caller can translate or classify
errors by it. A code, once released, keeps its meaning and is not removed.

No codes are defined yet. They arrive with stage 1 (limits, step budget) and stage 2 (syntax of each flavour),
together with the test that compares this file with the source.
