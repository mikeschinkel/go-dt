An app is meant to call EnsureUserHomeDir early and refuse to run if it fails; after that, GetUserHomeDir is freely available with no error to check. The implementation overlooked concurrent callers.

It showed up in Javert, whose command-line tests run several commands at once in one process, each calling EnsureUserHomeDir through go-cliutil's Initialize. `go test -race` reports 12 races there. A scratch test reproduced the home directory race against v0.9.0; the logger race was found by reading the code. A survey of go-dt's package variables found no others that are written after startup.
