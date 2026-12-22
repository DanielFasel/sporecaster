package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/internal/loader"
	"github.com/DanielFasel/sporecaster/internal/scaffold"
	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify"
	golang "github.com/DanielFasel/sporecaster/internal/verify/golang"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
	"github.com/DanielFasel/sporecaster/internal/verify/rails"
	"github.com/DanielFasel/sporecaster/internal/visualizer"
)

var supportedLanguages = []string{"golang", "rails"}

// inspectAddr is where inspect serves its page: a loopback address, as an IP
// so the address bound is the one printed. visualizer.Serve refuses any
// other.
const inspectAddr = "127.0.0.1:7171"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "verify":
		path, root := sporePath(os.Args[2:])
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
		if !verify.Run(checker, s, root, os.Stdout) {
			os.Exit(1)
		}

	case "inspect":
		path, root := sporePath(os.Args[2:])
		s, err := loader.Load(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		var results []spore.Result
		if checker, err := checkerFor(s.Language); err == nil {
			results = checker.Run(s, root)
		}
		fmt.Printf("visualizing spore: %s\n", s.App)
		fmt.Printf("serving at http://%s\n", inspectAddr)
		if err := visualizer.Serve(s, results, inspectAddr); err != nil {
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
		var mode scaffold.Mode
		for _, m := range []struct {
			set  bool
			mode scaffold.Mode
		}{{*newProject, scaffold.New}, {*existing, scaffold.Existing}, {*update, scaffold.Update}} {
			if m.set {
				modes++
				mode = m.mode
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
		if lang == "" && mode == scaffold.Update {
			l, err := loader.Language("spore.yaml")
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: --update reads the language from ./spore.yaml: %v\n", err)
				os.Exit(1)
			}
			lang = l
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

		if err := scaffold.Run(".", mode, lang, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

// sporePath returns the spore.yaml a command's arguments name — a file, or
// the directory that holds it; ./spore.yaml by default — and the project
// root, the directory it is in, where the code and spore.md are checked.
func sporePath(args []string) (path, root string) {
	path = "spore.yaml"
	if len(args) > 0 {
		path = args[0]
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		path = filepath.Join(path, "spore.yaml")
	}
	root = filepath.Dir(path)
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	return path, root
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
// intent checker, which is language-independent and always runs.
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
	fmt.Println("  verify [path]   verify the project of a spore.yaml, or of the directory holding it (default: ./spore.yaml)")
	fmt.Println("  init            scaffold or convert a project")
	fmt.Println("  inspect [path]  launch the web visualizer for the same (default: ./spore.yaml)")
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
