package harvey

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/rsdoiel/repl"
	"gopkg.in/yaml.v3"
)

// configPath is the settings file, in the current directory.
var configPath = filepath.Join("agents", "harvey.yaml")

// loadConfig checks the settings file. A missing file is fine. There are no
// settings yet, so the file must be empty.
func loadConfig(path string) error {
	src, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case errors.Is(err, fs.ErrPermission):
		return repl.WithExitCode(exitNoPermission, err)
	case err != nil:
		return repl.WithExitCode(exitIO, err)
	}
	if err := checkEmpty(src); err != nil {
		return repl.WithExitCode(exitConfig, fmt.Errorf("%s: %w", path, err))
	}
	return nil
}

// checkEmpty accepts YAML that sets nothing.
func checkEmpty(src []byte) error {
	dec := yaml.NewDecoder(bytes.NewReader(src))
	for n := 0; ; n++ {
		var doc any
		err := dec.Decode(&doc)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if n > 0 {
			return errors.New("more than one YAML document")
		}
		if m, ok := doc.(map[string]any); doc != nil && (!ok || len(m) > 0) {
			return errors.New("has settings, and there are none yet")
		}
	}
}
