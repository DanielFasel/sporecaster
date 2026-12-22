package rails

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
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
	Classes   []class  `json:"classes"`
}

// class is a class in one of the directories under app/ that the app added
// itself, such as app/services.
type class struct {
	Name string `json:"name"`
	Dir  string `json:"dir"` // app/services
	File string `json:"file"`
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
	RackApp    string `json:"rack_app"` // a Rack app's constant, mounted or routed to
	Inline     bool   `json:"inline"`   // a block or lambda, which has no name
	Engine     string `json:"engine"`   // the engine it is registered inside, if any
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
	Macro      string `json:"macro"`
	Name       string `json:"name"`
	ForeignKey string `json:"foreign_key"`
	JoinTable  string `json:"join_table"`
	Invalid    string `json:"invalid"` // why Rails rejects it, if it does
}

// bootTimeout bounds how long the app may take to boot and report, and
// pipeTimeout how long verify then waits for processes the app started,
// which may hold its output open long after it ends.
const (
	bootTimeout = 3 * time.Minute
	pipeTimeout = 5 * time.Second
)

// boot runs app.rb in the app at root, through bin/rails runner in the test
// environment, and returns what the app reports. The bundle is frozen, so
// booting does not rewrite Gemfile.lock; and should the app's own Bundler
// config unfreeze it and the boot rewrite it, boot puts it back and fails.
// When the app does not boot, the error carries the end of its own output.
func boot(root string) (*app, error) {
	// The runner starts in root, so a relative root would be resolved twice.
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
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
	lockPath := filepath.Join(root, "Gemfile.lock")
	lock, lockErr := os.ReadFile(lockPath)

	ctx, cancel := context.WithTimeout(context.Background(), bootTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, rails, "runner", "-e", "test", "-")
	cmd.Dir = root
	cmd.Stdin = bytes.NewReader(appScript)
	cmd.Env = append(os.Environ(), "BUNDLE_FROZEN=true", "SPORECASTER_OUT="+out.Name())
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	cmd.WaitDelay = pipeTimeout
	err = cmd.Run()
	if lockErr == nil {
		if after, _ := os.ReadFile(lockPath); !bytes.Equal(after, lock) {
			if werr := os.WriteFile(lockPath, lock, 0o644); werr != nil {
				return nil, fmt.Errorf("booting the app rewrote Gemfile.lock, and putting it back failed: %v", werr)
			}
			return nil, fmt.Errorf("booting the app rewrote Gemfile.lock, so verify put it back: the app's Bundler config unfreezes the bundle (BUNDLE_FROZEN in .bundle/config) — run bundle install, then verify again")
		}
	}
	// A process the app left running may hold the output open; once the app
	// itself has exited cleanly, what it reported stands.
	if err != nil && !(errors.Is(err, exec.ErrWaitDelay) && cmd.ProcessState != nil && cmd.ProcessState.Success()) {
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
