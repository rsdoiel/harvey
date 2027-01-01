package harvey

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rsdoiel/repl"
	"gopkg.in/yaml.v3"
)

// configPath is the settings file, in the current directory.
var configPath = filepath.Join("agents", "harvey.yaml")

// defaultContextTokens is the context window when none is set.
const defaultContextTokens = 8192

// config is what the settings file may set.
type config struct {
	Model         string   `yaml:"model"`
	ContextTokens *int     `yaml:"context_tokens"`
	Sets          []string `yaml:"sets"` // cmarkfind index sets to search
}

// contextTokens is the size of the context window.
func (c config) contextTokens() int {
	if c.ContextTokens == nil {
		return defaultContextTokens
	}
	return *c.ContextTokens
}

// loadConfig reads the settings file. A missing file sets nothing.
func loadConfig(path string) (config, error) {
	src, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return config{}, nil
	case errors.Is(err, fs.ErrPermission):
		return config{}, repl.WithExitCode(exitNoPermission, err)
	case err != nil:
		return config{}, repl.WithExitCode(exitIO, err)
	}
	cfg, err := parseConfig(src)
	if err != nil {
		return config{}, repl.WithExitCode(exitConfig, fmt.Errorf("%s: %w", path, oneLine(err)))
	}
	return cfg, nil
}

// parseConfig accepts one YAML mapping of the known keys, or nothing.
func parseConfig(src []byte) (config, error) {
	var cfg, more config
	dec := yaml.NewDecoder(bytes.NewReader(src))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err == io.EOF {
		return cfg, nil
	} else if err != nil {
		return cfg, err
	}
	if err := dec.Decode(&more); err != io.EOF {
		return cfg, errors.New("more than one YAML document")
	}
	if n := cfg.ContextTokens; n != nil && *n < 1 {
		return cfg, errors.New("context_tokens must be more than 0")
	}
	return cfg, nil
}

// oneLine is err on one line: the YAML package reports on several.
func oneLine(err error) error {
	return errors.New(strings.Join(strings.Fields(err.Error()), " "))
}
