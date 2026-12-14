// Package regex matches the regular expressions of XPath 3.1 and of XML Schema with an engine written from the
// specifications, without the regexp package of the standard library.
//
// Two flavours are supported. [CompileXPath] reads the syntax of XPath and XQuery Functions and Operators 3.1,
// section 5.6: the XML Schema syntax with anchors, reluctant quantifiers, capturing groups and the flags s, m, i,
// x and q; a match may start anywhere in the input. [CompileXSD] reads the syntax of XML Schema Part 2:
// Datatypes Second Edition, appendix F; such an expression always matches the whole input.
//
// Matching never backtracks: all possible ways of matching advance through the input together, so the time is
// linear in the length of the input for every expression. An expression whose counted repetitions are so large
// that this work would exceed the limits is not rejected when compiled; matching it returns an error with the
// code [CodeBudget] if, on the given input, the limit is in fact reached.
//
// Back-references are parsed and checked, but not matched yet: compiling an expression that has one returns an
// error with the code [CodeBackReference].
//
// The character categories and case variants come from the unicode package of the Go release in use, so they
// follow its version of Unicode ([UnicodeVersion]).
//
// A compiled [Regexp] is immutable and safe for concurrent use.
package regex
