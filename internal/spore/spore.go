package spore

// AreaDir is the directory, beside the root spore.md and spore.yaml, that
// holds a split spore's areas: spore/<area>.md, and spore/<area>.yaml where
// the language declares shape in spore.yaml.
const AreaDir = "spore"

// AreaFile is where an area's file with the extension ext lives, relative to
// the project root, as messages name it.
func AreaFile(area, ext string) string { return AreaDir + "/" + area + ext }

type Result struct {
	Zoom        int      `json:"zoom"`
	Label       string   `json:"label"`
	PackageName string   `json:"package_name"`
	OK          bool     `json:"ok"`
	Issues      []string `json:"issues"`
	// Notes are what a passing check leaves open, such as the questions a
	// seed file still carries; they are reported, and fail nothing.
	Notes []string `json:"notes,omitempty"`
}

type File struct {
	Name string `yaml:"name" json:"name"`
	Role string `yaml:"role" json:"role"`
}

type Field struct {
	Name string `yaml:"name" json:"name"`
	Type string `yaml:"type" json:"type"`
}

type Method struct {
	Name      string `yaml:"name"      json:"name"`
	Signature string `yaml:"signature" json:"signature"`
}

type Export struct {
	Name        string   `yaml:"name"        json:"name"`
	Kind        string   `yaml:"kind"        json:"kind"`
	Type        string   `yaml:"type"        json:"type"`
	Description string   `yaml:"description" json:"description"`
	Signature   string   `yaml:"signature"   json:"signature"`
	Fields      []Field  `yaml:"fields"      json:"fields"`
	Methods     []Method `yaml:"methods"     json:"methods"`
	Implements  []string `yaml:"implements"  json:"implements"`
}

type Package struct {
	Name        string   `yaml:"name"          json:"name"`
	Parent      string   `yaml:"parent"        json:"parent"`
	Kind        string   `yaml:"kind"          json:"kind"`
	GoPath      string   `yaml:"go_path"       json:"go_path"`
	Description string   `yaml:"description"   json:"description"`
	Files       []File   `yaml:"files"         json:"files"`
	Imports     []string `yaml:"imports"       json:"imports"`
	Exports     []Export `yaml:"exports"       json:"exports"`
	// Area is the area whose spore/<area>.yaml declares the package, or ""
	// for the root spore.yaml. The loader sets it; it is never written.
	Area string `yaml:"-" json:"area"`
}

type ErrorHandling struct {
	TerminatesAt         string `yaml:"terminates_at"          json:"terminates_at"`
	SentinelsAreExported bool   `yaml:"sentinels_are_exported" json:"sentinels_are_exported"`
	Strategy             string `yaml:"strategy"               json:"strategy"`
}

type Command struct {
	Name        string `yaml:"name"        json:"name"`
	Usage       string `yaml:"usage"       json:"usage"`
	Description string `yaml:"description" json:"description"`
	Feature     string `yaml:"feature"     json:"feature"`
	Area        string `yaml:"-"           json:"area"` // as Package.Area
}

type ExternalChannel struct {
	Name        string    `yaml:"name"        json:"name"`
	Type        string    `yaml:"type"        json:"type"`
	Description string    `yaml:"description" json:"description"`
	HandledBy   string    `yaml:"handled_by"  json:"handled_by"`
	Commands    []Command `yaml:"commands"    json:"commands"`
}

type Goroutine struct {
	Name      string `yaml:"name"       json:"name"`
	StartedBy string `yaml:"started_by" json:"started_by"`
	StoppedBy string `yaml:"stopped_by" json:"stopped_by"`
}

type InternalChannel struct {
	Name      string   `yaml:"name"      json:"name"`
	Type      string   `yaml:"type"      json:"type"`
	OwnedBy   string   `yaml:"owned_by"  json:"owned_by"`
	Senders   []string `yaml:"senders"   json:"senders"`
	Receivers []string `yaml:"receivers" json:"receivers"`
	ClosedBy  string   `yaml:"closed_by" json:"closed_by"`
}

type FlowStep struct {
	Package string `yaml:"package" json:"package"`
	Action  string `yaml:"action"  json:"action"`
}

type Flow struct {
	Name    string     `yaml:"name"    json:"name"`
	Trigger string     `yaml:"trigger" json:"trigger"`
	Steps   []FlowStep `yaml:"steps"   json:"steps"`
	Outcome string     `yaml:"outcome" json:"outcome"`
	Feature string     `yaml:"feature" json:"feature"`
	Area    string     `yaml:"-"       json:"area"` // as Package.Area
}

type Spore struct {
	App              string            `yaml:"app"               json:"app"`
	Description      string            `yaml:"description"       json:"description"`
	Language         string            `yaml:"language"          json:"language"`
	GoLayout         string            `yaml:"go_layout"         json:"go_layout"`
	ErrorHandling    ErrorHandling     `yaml:"error_handling"    json:"error_handling"`
	Packages         []Package         `yaml:"packages"          json:"packages"`
	ExternalChannels []ExternalChannel `yaml:"external_channels" json:"external_channels"`
	Goroutines       []Goroutine       `yaml:"goroutines"        json:"goroutines"`
	InternalChannels []InternalChannel `yaml:"internal_channels" json:"internal_channels"`
	Flows            []Flow            `yaml:"flows"             json:"flows"`
}
