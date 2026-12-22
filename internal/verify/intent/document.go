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
}

type placeholder struct {
	line int
	text string
}

type feature struct {
	ID    string
	Title string
}

var (
	featureHeading = regexp.MustCompile(`^###\s+([^\s:]+):\s+(.+)$`)
	featureID      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	codeSpan       = regexp.MustCompile("`([^`\n]+)`")
	placeholderRE  = regexp.MustCompile(`\{\{[^{}]*\}\}`)
)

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
		if strings.HasPrefix(trimmed, "## ") {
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

// codeSpans returns every `inline code` token in the named section.
func (d document) codeSpans(section string) map[string]bool {
	spans := map[string]bool{}
	for _, m := range codeSpan.FindAllStringSubmatch(d.sections[section], -1) {
		spans[strings.TrimSpace(m[1])] = true
	}
	return spans
}
