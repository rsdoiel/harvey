package harvey

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/rsdoiel/repl"
)

const markForm = "mark 1|2|3 [NOTE]"

// markOffer follows an answer. An answer that is not marked stays blank.
const markOffer = "[mark it: /mark 1 good, 2 partly, 3 wrong, then a note if you like]\n"

var markNames = map[string]string{"1": "good", "2": "partly", "3": "wrong"}

// mark records how good the last answer was: this run's, or else the last one
// in the log that was written last.
func (a *app) mark(_ context.Context, s *repl.Session, args []string) error {
	text := strings.TrimSpace(strings.Join(args, " "))
	digit, note := text, ""
	if i := strings.IndexFunc(text, unicode.IsSpace); i >= 0 {
		digit, note = text[:i], strings.TrimSpace(text[i:])
	}
	verdict := verdictData{Mark: markNames[digit], Note: note}
	if verdict.Mark == "" {
		return usage(markForm)
	}
	path := a.log.path
	if a.log.answered == "" || path == "" {
		var err error
		if path, err = lastLog(); err != nil {
			return err
		}
	}
	list, err := readWholeLog(path)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(reversed(list), func(e event) bool { return e.Kind == kindAnswer })
	if i < 0 {
		return noInput("no answer to mark in %s", path)
	}
	id := reversed(list)[i].Question
	log := sessionLog{path: path}
	if err := log.add(id, kindVerdict, verdict); err != nil {
		return err
	}
	if err := render(path, id); err != nil {
		return err
	}
	return emit(s, fmt.Sprintf("marked %s: %s\n", id, verdict.Mark))
}

func reversed(list []event) []event {
	back := slices.Clone(list)
	slices.Reverse(back)
	return back
}

func noInput(format string, args ...any) error {
	return repl.WithExitCode(exitNoInput, fmt.Errorf(format, args...))
}

// logFiles lists the session logs, oldest started first.
func logFiles() ([]string, error) {
	list, err := filepath.Glob(filepath.Join(logDir, "*.jsonl"))
	return list, logError(err)
}

// lastLog is the log that was written last.
func lastLog() (string, error) {
	list, err := logFiles()
	if err != nil {
		return "", err
	}
	last, when := "", time.Time{}
	for _, path := range list {
		info, err := os.Stat(path)
		if err != nil {
			return "", logError(err)
		}
		if t := info.ModTime(); !t.Before(when) {
			last, when = path, t
		}
	}
	if last == "" {
		return "", noInput("no answer to mark: %s has no log", logDir)
	}
	return last, nil
}

// readLog reads the log in a file.
func readLog(path string) ([]event, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, noInput("no log %s", path)
	}
	if err != nil {
		return nil, logError(err)
	}
	defer f.Close()
	list, err := readEvents(f)
	if err != nil {
		return nil, repl.WithExitCode(exitData, fmt.Errorf("%s: %w", path, err))
	}
	return list, nil
}

// readWholeLog reads a log that is to be added to: a line after an unfinished
// one would leave a log that cannot be read.
func readWholeLog(path string) ([]event, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, logError(err)
	}
	if len(text) > 0 && text[len(text)-1] != '\n' {
		return nil, repl.WithExitCode(exitData, fmt.Errorf("%s: the last line is not finished", path))
	}
	return readLog(path)
}
