package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/assets"
	"github.com/DanielFasel/sporecaster/internal/loader"
	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify"
	golang "github.com/DanielFasel/sporecaster/internal/verify/golang"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
	"github.com/DanielFasel/sporecaster/internal/verify/rails"
	"github.com/DanielFasel/sporecaster/internal/visualizer"
)

var supportedLanguages = []string{"golang"}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "verify":
		path := "spore.yaml"
		if len(os.Args) > 2 {
			path = os.Args[2]
		}
		s, err := loader.Load(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		checker, err := checkerFor(s.Language)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("verifying spore: %s\n\n", s.App)
		if !verify.Run(checker, s, ".") {
			os.Exit(1)
		}

	case "inspect":
		path := "spore.yaml"
		if len(os.Args) > 2 {
			path = os.Args[2]
		}
		s, err := loader.Load(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		var results []spore.Result
		if checker, err := checkerFor(s.Language); err == nil {
			results = checker.Run(s, ".")
		}
		addr := ":7171"
		fmt.Printf("visualizing spore: %s\n", s.App)
		fmt.Printf("serving at http://localhost%s\n", addr)
		if err := visualizer.Serve(s, results, addr); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	case "init":
		initCmd := flag.NewFlagSet("init", flag.ExitOnError)
		newProject := initCmd.Bool("new", false, "scaffold a brand-new project")
		existing := initCmd.Bool("existing", false, "add sporecaster to an existing project")
		update := initCmd.Bool("update", false, "refresh the files sporecaster owns under .sporecaster/")
		language := initCmd.String("language", "", "target language (required for --new and --existing)")
		initCmd.Usage = printInitUsage
		initCmd.Parse(os.Args[2:])

		modes := 0
		mode := ""
		for _, m := range []struct {
			set  bool
			name string
		}{{*newProject, "new"}, {*existing, "existing"}, {*update, "update"}} {
			if m.set {
				modes++
				mode = m.name
			}
		}
		if modes == 0 {
			printInitUsage()
			os.Exit(1)
		}
		if modes > 1 {
			fmt.Fprintln(os.Stderr, "error: --new, --existing and --update are mutually exclusive")
			os.Exit(1)
		}

		lang := *language
		if lang == "" && mode == "update" {
			s, err := loader.Load("spore.yaml")
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: --update reads the language from ./spore.yaml: %v\n", err)
				os.Exit(1)
			}
			lang = s.Language
		}
		if lang == "" {
			fmt.Fprintln(os.Stderr, "error: --language is required")
			fmt.Fprintln(os.Stderr)
			printLanguages()
			os.Exit(1)
		}
		if !isSupported(lang) {
			fmt.Fprintf(os.Stderr, "error: unsupported language %q\n\n", lang)
			printLanguages()
			os.Exit(1)
		}

		if err := runInit(mode, lang, "."); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

// toolDir holds the files sporecaster owns in a project. `init --update`
// overwrites them; nothing outside it is ever overwritten.
const toolDir = ".sporecaster"

type output struct {
	path string
	data []byte
}

// runInit writes a project's files. The project owns spore.md, spore.yaml,
// AGENTS.md and progress.md: they are written only when missing and never by
// --update. Sporecaster owns everything under .sporecaster/: --new and
// --existing write those files when missing, --update rewrites them.
func runInit(mode, language, root string) error {
	tool := []output{
		{filepath.Join(root, toolDir, "method.md"), assets.Method},
		{filepath.Join(root, toolDir, "agents", "architect.md"), assets.AgentArchitect},
		{filepath.Join(root, toolDir, "agents", "builder.md"), assets.AgentBuilder},
		{filepath.Join(root, toolDir, "agents", "debugger.md"), assets.AgentDebugger},
		{filepath.Join(root, toolDir, "agents", "reviewer.md"), assets.AgentReviewer},
	}
	if ref := languageReference(language); ref != nil {
		tool = append(tool, output{filepath.Join(root, toolDir, "reference", language+".md"), ref})
	}
	convert := filepath.Join(root, toolDir, "agents", "convert.md")
	if mode == "existing" || (mode == "update" && fileExists(convert)) {
		// convert.md is deleted once a conversion is complete; --update must
		// not bring it back.
		tool = append(tool, output{convert, assets.AgentConvert})
	}

	if mode == "update" {
		for _, o := range tool {
			if err := writeFile(o.path, o.data, true); err != nil {
				return err
			}
		}
		fmt.Println()
		fmt.Println("refreshed the files under " + toolDir + "/. spore.md, spore.yaml, AGENTS.md and progress.md were not touched.")
		return nil
	}

	tmpl, err := sporeTemplate(language)
	if err != nil {
		return err
	}
	agentsPath := filepath.Join(root, "AGENTS.md")
	agentsExisted := fileExists(agentsPath)
	owned := []output{
		{filepath.Join(root, "spore.md"), assets.TemplateIntent},
		{filepath.Join(root, "spore.yaml"), tmpl},
		{agentsPath, assets.TemplateAgents},
		{filepath.Join(root, "progress.md"), []byte(progressContent(mode))},
	}
	for _, o := range append(owned, tool...) {
		if err := writeFile(o.path, o.data, false); err != nil {
			return err
		}
	}

	fmt.Println()
	if agentsExisted {
		fmt.Println("AGENTS.md already exists: add a pointer to " + toolDir + "/agents/ and to spore.md and spore.yaml so agents find them.")
	}
	if mode == "new" {
		fmt.Println("project initialized.")
		fmt.Println("describe the app in spore.md, define its shape in spore.yaml, then run `sporecaster verify`.")
	} else {
		fmt.Println("sporecaster added to existing project.")
		fmt.Println("open " + toolDir + "/agents/convert.md for next steps, then run `sporecaster verify`.")
	}
	return nil
}

func languageReference(language string) []byte {
	switch language {
	case "golang":
		return assets.ReferenceGolang
	default:
		return nil
	}
}

func sporeTemplate(language string) ([]byte, error) {
	switch language {
	case "golang":
		return assets.TemplateGolang, nil
	default:
		return nil, fmt.Errorf("no template for language %q", language)
	}
}

func progressContent(mode string) string {
	if mode == "new" {
		return "# Progress\n\n## Status: Ready\n\n" +
			"Project initialized with sporecaster. spore.md states the intent, spore.yaml the shape.\n\n" +
			"Start building — run `sporecaster verify` at any time to check alignment.\n"
	}
	return "# Conversion Progress\n\n## Status: In Progress\n\n" +
		"Converting existing project to sporecaster management.\n\n" +
		"### Steps\n\n" +
		"- [ ] Map existing packages to `spore.yaml` — Zoom 1 passes\n" +
		"- [ ] Declare import relationships — Zoom 2 import checks pass\n" +
		"- [ ] Declare CLI commands in external_channels — Zoom 2 CLI checks pass\n" +
		"- [ ] Declare exports (functions, structs, interfaces) — Zoom 3 passes\n" +
		"- [ ] Write spore.md: intent, components, features; link commands, routes and flows to features — Zoom 0 passes\n" +
		"- [ ] `sporecaster verify` passes clean at all zoom levels\n" +
		"- [ ] Delete `.sporecaster/agents/convert.md` — conversion complete\n"
}

// writeFile writes data to path, creating directories. An existing file is
// skipped unless overwrite is set.
func writeFile(path string, data []byte, overwrite bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", path, err)
	}
	existed := fileExists(path)
	if existed && !overwrite {
		fmt.Printf("  skip  %s (already exists)\n", path)
		return nil
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	verb := "wrote"
	if existed {
		verb = "updated"
	}
	fmt.Printf("  %-6s %s\n", verb, path)
	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isSupported(lang string) bool {
	for _, l := range supportedLanguages {
		if l == lang {
			return true
		}
	}
	return false
}

// checkerFor returns the language checker for language combined with the
// intent checker, which is language-independent and reports nothing unless
// the spore names an intent document.
func checkerFor(language string) (verify.Checker, error) {
	var lang verify.Checker
	switch language {
	case "golang":
		lang = golang.Checker{}
	case "rails":
		lang = rails.Checker{}
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
	return verify.Combine(intent.Checker{}, lang), nil
}

func printUsage() {
	fmt.Println("sporecaster — spec-driven development tool")
	fmt.Println()
	fmt.Println("commands:")
	fmt.Println("  verify [path]   verify codebase against spore.yaml (default: ./spore.yaml)")
	fmt.Println("  init            scaffold or convert a project")
	fmt.Println("  inspect [path]  launch web visualizer (default: ./spore.yaml)")
	fmt.Println()
	fmt.Println("run `sporecaster init` without flags for init usage.")
}

func printInitUsage() {
	fmt.Println("usage:")
	fmt.Println("  sporecaster init --new --language <lang>")
	fmt.Println("  sporecaster init --existing --language <lang>")
	fmt.Println("  sporecaster init --update")
	fmt.Println()
	fmt.Println("flags:")
	fmt.Println("  --new               scaffold a brand-new project")
	fmt.Println("  --existing          add sporecaster to an existing project")
	fmt.Println("  --update            refresh the files sporecaster owns under .sporecaster/")
	fmt.Println("  --language string   target language (required for --new and --existing;")
	fmt.Println("                      --update reads it from ./spore.yaml)")
	fmt.Println()
	printLanguages()
	fmt.Println()
	fmt.Println("examples:")
	fmt.Println("  sporecaster init --new --language golang")
	fmt.Println("  sporecaster init --existing --language golang")
	fmt.Println("  sporecaster init --update")
}

func printLanguages() {
	fmt.Println("supported languages:")
	for _, l := range supportedLanguages {
		fmt.Printf("  %s\n", l)
	}
}
