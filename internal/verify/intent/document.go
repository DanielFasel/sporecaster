package intent

import (
	"regexp"
	"strings"
)

// document is the parsed form of an intent document (spore.md). Only the parts
// that can be cross-referenced against the spore are extracted; the prose
// itself is for humans and is never interpreted.
type document struct {
	// sections maps a normalised "## " heading to the text under it, with
	// fenced code blocks removed so examples never count as declarations.
	sections map[string]string
	features []feature
	// badHeadings are "### " lines inside the features section that do not
	// follow the "<id>: <title>" convention.
	badHeadings []string
	// placeholders are the {{…}} a template left, outside code and comments.
	placeholders []placeholder
	// status is the word on a "Status: **<word>**" line before the first
	// section, "" without one; statusLine is that line's number.
	status     string
	statusLine int
}

type placeholder struct {
	line int
	text string
}

type feature struct {
	ID    string
	Title string
	// Serves lists the `code spans` on the feature's **Serves.** line: the
	// entry points a language's checker links to it, in order.
	Serves []string
	// SupersededBy is the feature named on a **Superseded by** line: the
	// one that replaces this feature once it lands. Superseded is true
	// when the line is there, even if it names nothing.
	Superseded   bool
	SupersededBy string
}

var (
	featureHeading = regexp.MustCompile(`^###\s+([^\s:]+):\s+(.+)$`)
	featureID      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	codeSpan       = regexp.MustCompile("`([^`\n]+)`")
	placeholderRE  = regexp.MustCompile(`\{\{[^{}]*\}\}`)
	statusRE       = regexp.MustCompile(`^Status:\s*\*\*([^*]+)\*\*`)
)

// servesMark opens the paragraph that lists what a feature serves.
const servesMark = "**Serves.**"

// supersededMark opens the line naming the feature that replaces this one.
const supersededMark = "**Superseded by**"

func parse(text string) document {
	doc := document{sections: map[string]string{}}
	current := ""
	inFence := false
	var body strings.Builder

	flush := func() {
		if current != "" {
			doc.sections[current] = body.String()
		}
		body.Reset()
	}

	inComment := false
	inServes := false
	beforeSections := true
	for i, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		// HTML comments hold authoring guidance; a commented-out heading
		// must not count as a declared section or feature.
		if inComment {
			if strings.Contains(trimmed, "-->") {
				inComment = false
			}
			continue
		}
		if !inFence && strings.HasPrefix(trimmed, "<!--") {
			inComment = !strings.Contains(trimmed, "-->")
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, p := range placeholderRE.FindAllString(codeSpan.ReplaceAllString(line, ""), -1) {
			doc.placeholders = append(doc.placeholders, placeholder{line: i + 1, text: p})
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			inServes = false
		}
		if beforeSections && doc.statusLine == 0 {
			if m := statusRE.FindStringSubmatch(trimmed); m != nil {
				doc.status = strings.ToLower(strings.TrimSpace(m[1]))
				doc.statusLine = i + 1
			}
		}
		if strings.HasPrefix(trimmed, "## ") {
			beforeSections = false
			flush()
			current = normalise(strings.TrimPrefix(trimmed, "## "))
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			// The document title closes any open section.
			flush()
			current = ""
			continue
		}
		if current == "features" && strings.HasPrefix(trimmed, "### ") {
			if m := featureHeading.FindStringSubmatch(trimmed); m != nil {
				doc.features = append(doc.features, feature{ID: m[1], Title: m[2]})
			} else {
				doc.badHeadings = append(doc.badHeadings, trimmed)
			}
		}
		if current == "features" && len(doc.features) > 0 && strings.HasPrefix(trimmed, supersededMark) {
			f := &doc.features[len(doc.features)-1]
			f.Superseded = true
			if m := codeSpan.FindStringSubmatch(trimmed); m != nil {
				f.SupersededBy = strings.TrimSpace(m[1])
			}
		}
		if current == "features" && len(doc.features) > 0 && strings.HasPrefix(trimmed, servesMark) {
			inServes = true
		}
		if inServes {
			f := &doc.features[len(doc.features)-1]
			for _, m := range codeSpan.FindAllStringSubmatch(line, -1) {
				f.Serves = append(f.Serves, strings.TrimSpace(m[1]))
			}
		}
		body.WriteString(line)
		body.WriteString("\n")
	}
	flush()
	return doc
}

// normalise turns a heading such as "Features and flows" into its first word,
// lower-cased, so authors may extend headings without breaking the check.
func normalise(heading string) string {
	fields := strings.Fields(strings.ToLower(heading))
	if len(fields) == 0 {
		return ""
	}
	return strings.Trim(fields[0], ":")
}

func (d document) hasFeature(id string) bool {
	for _, f := range d.features {
		if f.ID == id {
			return true
		}
	}
	return false
}

// listNames returns, for each list item in the named section, its first
// `inline code` token: the name the item is about, as in "## Areas", where
// the rest of the line may use code spans freely.
func (d document) listNames(section string) map[string]bool {
	names := map[string]bool{}
	for _, line := range strings.Split(d.sections[section], "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "- ") {
			continue
		}
		if m := codeSpan.FindStringSubmatch(line); m != nil {
			names[strings.TrimSpace(m[1])] = true
		}
	}
	return names
}

// codeSpans returns every `inline code` token in the named section.
func (d document) codeSpans(section string) map[string]bool {
	spans := map[string]bool{}
	for _, m := range codeSpan.FindAllStringSubmatch(d.sections[section], -1) {
		spans[strings.TrimSpace(m[1])] = true
	}
	return spans
}

// Document is spore.md as a language's checker reads it, to link what an
// app records about itself — its models, its routes — to the intent.
type Document struct {
	// Components holds every `code span` under "## Components".
	Components map[string]bool
	// Features lists the features in order, each with what it serves.
	Features []Feature
	// Dependencies holds every `code span` under "## Dependencies": the
	// libraries the app depends on directly, each with why it is there.
	Dependencies map[string]bool
}

// Feature is a feature heading and the entries on its **Serves.** line.
type Feature struct {
	ID     string
	Serves []string
}

// Read reads the spore.md in root and, in a spore split into areas, every
// spore/<area>.md, as one document: the components, features and
// dependencies of all of them. A missing root file is an error wrapping
// fs.ErrNotExist; zoom 0 reports it, so a caller need not say why.
func Read(root string) (*Document, error) {
	sp, err := readSpec(root)
	if err != nil {
		return nil, err
	}
	d := &Document{Components: map[string]bool{}, Dependencies: map[string]bool{}}
	for _, p := range sp.parts {
		for name := range p.doc.codeSpans("components") {
			d.Components[name] = true
		}
		for name := range p.doc.codeSpans("dependencies") {
			d.Dependencies[name] = true
		}
		for _, f := range p.doc.features {
			d.Features = append(d.Features, Feature{ID: f.ID, Serves: f.Serves})
		}
	}
	return d, nil
}
