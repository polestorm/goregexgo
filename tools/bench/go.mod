module github.com/polestorm/goregexgo/tools/bench

go 1.26.0

require (
	github.com/coregx/coregex v0.12.24
	github.com/dlclark/regexp2 v1.12.0
	github.com/grafana/regexp v0.0.0-20261125153703-2a302228d4e4
	github.com/polestorm/goregexgo v0.0.0
	github.com/wasilibs/go-re2 v1.13.0
)

require (
	github.com/coregx/ahocorasick v0.3.1 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

replace github.com/polestorm/goregexgo => ../..
