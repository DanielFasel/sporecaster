// Package assets embeds everything `sporecaster init` writes into a project.
//
// Templates seed the files the project owns (spore.md, spore.yaml,
// AGENTS.md). The method document, agents and references are owned by
// sporecaster and written under .sporecaster/, where `init --update` can
// refresh them.
package assets

import _ "embed"

//go:embed method.md
var Method []byte

//go:embed agents/architect.md
var AgentArchitect []byte

//go:embed agents/builder.md
var AgentBuilder []byte

//go:embed agents/debugger.md
var AgentDebugger []byte

//go:embed agents/reviewer.md
var AgentReviewer []byte

//go:embed agents/convert.md
var AgentConvert []byte

//go:embed reference/golang.md
var ReferenceGolang []byte

//go:embed templates/spore.md
var TemplateIntent []byte

//go:embed templates/AGENTS.md
var TemplateAgents []byte

//go:embed templates/golang/spore.yaml
var TemplateGolang []byte
