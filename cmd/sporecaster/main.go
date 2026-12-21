package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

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
// replaces its contents; nothing outside it is overwritten.
const toolDir = ".sporecaster"

const (
	pointerStart = "<!-- sporecaster -->"
	pointerEnd   = "<!-- /sporecaster -->"
)

// runInit writes a project's files. The project owns spore.md, spore.yaml,
// progress.md and AGENTS.md: the first three are written only when missing,
// and AGENTS.md only ever gains or refreshes the marked sporecaster block.
// Sporecaster owns .sporecaster/: --new and --existing write its files when
// missing, --update rewrites them and removes files no longer shipped.
func runInit(mode, language, root string) error {
	dir := filepath.Join(root, toolDir)
	// convert.md is deleted once a conversion is complete; --update must not
	// bring it back.
	withConvert := mode == "existing" ||
		(mode == "update" && fileExists(filepath.Join(dir, "agents", "convert.md")))
	files, err := assets.ToolFiles(language, withConvert)
	if err != nil {
		return err
	}

	if mode != "update" {
		tmpl, err := assets.SporeTemplate(language)
		if err != nil {
			return err
		}
		for _, o := range []struct {
			path string
			data []byte
		}{
			{filepath.Join(root, "spore.md"), assets.TemplateIntent},
			{filepath.Join(root, "spore.yaml"), tmpl},
			{filepath.Join(root, "progress.md"), []byte(progressContent(mode))},
		} {
			if err := writeFile(o.path, o.data, false); err != nil {
				return err
			}
		}
	}

	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(p)), files[p], mode == "update"); err != nil {
			return err
		}
	}
	if mode == "update" {
		if err := removeUnshipped(dir, files); err != nil {
			return err
		}
	}
	if err := writeAgentsPointer(filepath.Join(root, "AGENTS.md")); err != nil {
		return err
	}

	fmt.Println()
	switch mode {
	case "new":
		fmt.Println("project initialized.")
		fmt.Println("describe the app in spore.md, define its shape in spore.yaml, then run `sporecaster verify`.")
	case "existing":
		fmt.Println("sporecaster added to existing project.")
		fmt.Println("open " + toolDir + "/agents/convert.md for next steps, then run `sporecaster verify`.")
	case "update":
		fmt.Println("refreshed " + toolDir + "/ and the sporecaster block in AGENTS.md. spore.md, spore.yaml and progress.md were not touched.")
	}
	return nil
}

// removeUnshipped deletes files under dir that keep is not shipping, and
// directories left empty, so .sporecaster/ holds exactly the current set.
func removeUnshipped(dir string, keep map[string][]byte) error {
	var stale, dirs []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if _, ok := keep[filepath.ToSlash(rel)]; !ok {
			stale = append(stale, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, p := range stale {
		if err := os.Remove(p); err != nil {
			return fmt.Errorf("removing %s: %w", p, err)
		}
		fmt.Printf("  %-7s %s\n", "removed", p)
	}
	for i := len(dirs) - 1; i > 0; i-- { // deepest first; never dir itself
		if entries, err := os.ReadDir(dirs[i]); err == nil && len(entries) == 0 {
			os.Remove(dirs[i])
		}
	}
	return nil
}

// writeAgentsPointer makes AGENTS.md carry the current sporecaster block:
// it creates the file if missing, replaces the block between the markers if
// present, and otherwise appends the block. The rest of the file is the
// project's and is never changed.
func writeAgentsPointer(path string) error {
	block := strings.TrimRight(string(assets.AgentsPointer), "\n")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return writeFile(path, []byte(block+"\n"), false)
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	s := string(data)
	var updated, verb string
	if i := strings.Index(s, pointerStart); i >= 0 {
		j := strings.Index(s[i:], pointerEnd)
		if j < 0 {
			return fmt.Errorf("%s: %q has no closing %q", path, pointerStart, pointerEnd)
		}
		updated = s[:i] + block + s[i+j+len(pointerEnd):]
		verb = "updated"
	} else {
		sep := "\n"
		if !strings.HasSuffix(s, "\n") {
			sep = "\n\n"
		}
		updated = s + sep + block + "\n"
		verb = "added"
	}
	if updated == s {
		fmt.Printf("  %-7s %s (sporecaster block current)\n", "ok", path)
		return nil
	}
	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	fmt.Printf("  %-7s %s (sporecaster block)\n", verb, path)
	return nil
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
		fmt.Printf("  %-7s %s (already exists)\n", "skip", path)
		return nil
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	verb := "wrote"
	if existed {
		verb = "updated"
	}
	fmt.Printf("  %-7s %s\n", verb, path)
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
