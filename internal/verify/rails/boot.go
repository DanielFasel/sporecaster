package rails

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// appScript is the Ruby that asks a booted app what it draws and defines.
//
//go:embed app.rb
var appScript []byte

// app is what a Rails app reports about itself through app.rb.
type app struct {
	Rails     string   `json:"rails"`
	Databases []string `json:"databases"`
	Routes    []route  `json:"routes"`
	Models    []model  `json:"models"`
}

type route struct {
	Verb       string `json:"verb"`
	Path       string `json:"path"`
	Source     string `json:"source"`
	App        bool   `json:"app"` // drawn by the app's own files
	Gem        string `json:"gem"` // or by this gem
	Controller string `json:"controller"`
	Action     string `json:"action"`
	Available  bool   `json:"available"` // the controller has the action
	Redirect   bool   `json:"redirect"`
	Mount      string `json:"mount"` // the mounted app's constant
}

type model struct {
	Name         string        `json:"name"`
	Table        string        `json:"table"`
	App          bool          `json:"app"`
	Gem          string        `json:"gem"`
	File         string        `json:"file"`
	Associations []association `json:"associations"`
}

type association struct {
	Macro            string `json:"macro"`
	Name             string `json:"name"`
	ClassName        string `json:"class_name"`
	ImpliedClassName string `json:"implied_class_name"`
	Through          string `json:"through"`
	Polymorphic      bool   `json:"polymorphic"`
	As               string `json:"as"`
	ForeignKey       string `json:"foreign_key"`
	JoinTable        string `json:"join_table"`
	Invalid          string `json:"invalid"` // why Rails rejects it, if it does
}

// bootTimeout bounds how long the app may take to boot and report.
const bootTimeout = 3 * time.Minute

// boot runs app.rb in the app at root, through bin/rails runner in the test
// environment, and returns what the app reports. The bundle is frozen, so
// booting never rewrites Gemfile.lock. When the app does not boot, the error
// carries the end of its own output.
func boot(root string) (*app, error) {
	rails := filepath.Join(root, "bin", "rails")
	if _, err := os.Stat(rails); err != nil {
		return nil, fmt.Errorf("no bin/rails in the project root")
	}
	out, err := os.CreateTemp("", "sporecaster-app-*.json")
	if err != nil {
		return nil, err
	}
	out.Close()
	defer os.Remove(out.Name())

	ctx, cancel := context.WithTimeout(context.Background(), bootTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, rails, "runner", "-e", "test", "-")
	cmd.Dir = root
	cmd.Stdin = bytes.NewReader(appScript)
	cmd.Env = append(os.Environ(), "BUNDLE_FROZEN=true", "SPORECASTER_OUT="+out.Name())
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("bin/rails runner -e test: %v\n%s", err, lastLines(withoutBacktrace(output.String()), 15))
	}

	data, err := os.ReadFile(out.Name())
	if err != nil {
		return nil, err
	}
	var a app
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("reading what the app reported: %w", err)
	}
	return &a, nil
}

// withoutBacktrace drops the "from file:line" lines of a Ruby backtrace, which
// would push the error itself off the end of what is shown.
func withoutBacktrace(s string) string {
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "from ") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = append([]string{"…"}, lines[len(lines)-n:]...)
	}
	return strings.Join(lines, "\n")
}
