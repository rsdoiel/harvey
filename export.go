package harvey

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/rsdoiel/repl"
)

const exportForm = "export [SESSION...]"

// judgeText opens an export, for the model that is to judge it.
const judgeText = "Judge each answer below from what was sent to the model: " +
	"1 good, 2 partly, 3 wrong. Reply with one line for each question: its id, then the number.\n"

// export writes questions and answers without their marks: every question of
// the named sessions, or else every marked question.
func (a *app) export(_ context.Context, s *repl.Session, args []string) error {
	paths, err := sessionPaths(args)
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, path := range paths {
		list, err := readLog(path)
		if len(args) == 0 && errors.Is(err, errLogVersion) {
			continue // not one of ours to export
		}
		if err != nil {
			return err
		}
		all, err := questions(list)
		if err != nil {
			return err
		}
		for _, q := range all {
			if len(args) > 0 || q.verdict != nil {
				b.WriteString("\n" + q.body())
			}
		}
	}
	if b.Len() == 0 {
		return noInput("nothing to export: mark an answer or name a session")
	}
	return emit(s, judgeText+b.String())
}

// sessionPaths are the logs of the named sessions, or all of them.
func sessionPaths(names []string) ([]string, error) {
	if len(names) == 0 {
		return logFiles()
	}
	var paths []string
	for _, name := range names {
		name = strings.TrimSuffix(name, ".jsonl")
		if name != filepath.Base(name) || strings.HasPrefix(name, ".") {
			return nil, usage(exportForm)
		}
		paths = append(paths, filepath.Join(logDir, name+".jsonl"))
	}
	return paths, nil
}
