package assets

import _ "embed"

//go:embed about_spore.md
var AboutSpore []byte

//go:embed agents/base/architect.md
var AgentArchitect []byte

//go:embed agents/base/builder.md
var AgentBuilder []byte

//go:embed agents/languages/golang/builder.md
var AgentGolangBuilder []byte

//go:embed agents/base/debugger.md
var AgentDebugger []byte

//go:embed agents/base/reviewer.md
var AgentReviewer []byte

//go:embed agents/base/convert.md
var AgentConvert []byte

//go:embed templates/architecture.md
var TemplateArchitecture []byte

//go:embed templates/golang/spore.yaml
var TemplateGolang []byte

//go:embed agents/languages/golang/go_reference.md
var GoReference []byte
