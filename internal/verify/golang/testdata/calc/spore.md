# calc

The intent half of the checker tests' fixture. The Go checker reads only
its features, to tie each to the tests that name it.

## Intent

Evaluates arithmetic expressions from the command line or over HTTP.

## Components

`calc` dispatches the commands to `parse`, `eval`, `ops`, `history` and
`web`, over the shared `expr` types.

## Features

### evaluate: Evaluate an expression

`calc eval <expression>` prints the result.

### serve: Evaluate over HTTP

`calc serve` answers expressions over HTTP.
