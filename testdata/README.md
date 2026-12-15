# Test data

| Path | What | In the repository |
|---|---|---|
| `sources.json` | the manifest of files by other authors: address pinned by a commit or a dated version, SHA-256 of every file | yes |
| `fetched/` | the files of the manifest, downloaded and verified by `tools/fetch` | no (ignored by git) |
| `qt3-matches-re.known` | the test cases of `fn/matches.re.xml` that apply and do not pass yet, with the reason; written by the test itself | yes |

Fetch everything, or check what is already there:

    go -C tools/fetch run . -root ../..
    go -C tools/fetch run . -root ../.. -check

A test that needs a fetched file is skipped with a hint when the file is missing.

## The files of the manifest

| File | Used by | Licence |
|---|---|---|
| `unicode/Blocks-15.0.0.txt` | `tools/gentables`: the block table behind `\p{IsX}` of the XPath flavour, built with Go 1.26 | Unicode License |
| `unicode/Blocks-17.0.0.txt` | `tools/gentables`: the same table built with Go 1.27 or later | Unicode License |
| `unicode/Blocks-3.1.txt` | `tools/gentables`: the block names of XML Schema Part 2, appendix F, for the XSD 1.0 flavour | Unicode License |
| `w3c/REC-xml-20001006.html` | `tools/gentables`: the name characters of XML 1.0 Second Edition behind `\i` and `\c` | W3C Document License |
| `qt3/fn/matches.re.xml` | `TestQT3MatchesRE` in `regex`: 1,009 test cases of regular expression syntax (three more are commented out in the file) | W3C Test Suite License, W3C 3-clause BSD License |
| `qt3/fn/matches.xml` | not used yet (stage 4) | as above |

The tables are regenerated with:

    go -C tools/gentables run . -root ../..

## How `fn/matches.re.xml` is run without an XPath processor

The tests are XPath expressions of a few fixed shapes: calls of `matches`, `every $s in tokenize(…, ',')
satisfies …`, `not`, `and`, sequences, and `let $d := codepoints-to-string(13)`. The test in
`regex/qt3_test.go` has a reader for exactly these shapes and fails on any other, so a change of the pinned file
cannot silently drop cases. Of the 1,009 test cases, 1,002 apply to XPath 3.1 with XSD 1.1 (three need XSD 1.0,
four are for XQuery only).
