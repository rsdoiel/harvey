package harvey

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/knowledge"
	"github.com/rsdoiel/passage"
	"github.com/rsdoiel/repl"
)

// kbPath is the knowledge base, in the current directory.
var kbPath = filepath.Join("agents", "knowledge.db")

// found is what the searches gave: the keywords searched for, the searches made
// and the passages they gave.
type found struct {
	keywords []string
	searches []searchData
	passages []excerpt
}

// hasMaterial reports whether there is anything to search.
func hasMaterial(cfg config) bool {
	_, err := os.Stat(kbPath)
	return len(cfg.Sets) > 0 || !errors.Is(err, fs.ErrNotExist)
}

// search asks the named index sets and the knowledge base for the sections that
// match the question. A question of common words alone searches nothing.
func search(ctx context.Context, cfg config, question string) (found, error) {
	f := found{keywords: passage.Keywords(passage.Words(question), nil)}
	if len(f.keywords) == 0 {
		return f, nil
	}
	if len(cfg.Sets) > 0 {
		if err := f.sets(ctx, cfg.Sets, question); err != nil {
			return f, err
		}
	}
	if _, err := os.Stat(kbPath); !errors.Is(err, fs.ErrNotExist) {
		if err := f.knowledge(ctx, question); err != nil {
			return f, repl.WithExitCode(exitData, fmt.Errorf("%s: %w", kbPath, err))
		}
	}
	return f, nil
}

// add records a search of source and the sections it gave.
func (f *found) add(source string, keywords []string, sections []passage.Section) {
	f.searches = append(f.searches, searchData{Source: source, Query: passage.Query(keywords)})
	for _, s := range sections {
		f.passages = append(f.passages, excerpt{s, source})
	}
}

// sets asks each cmarkfind index set. A file of a page that cannot be read is an
// input or output failure; anything else is a set that cannot be read.
func (f *found) sets(ctx context.Context, names []string, question string) error {
	noInput := func(err error) error { return repl.WithExitCode(exitNoInput, fmt.Errorf("cmarkfind: %w", err)) }
	cfg, err := corpus.LoadConfig()
	if err != nil {
		return noInput(err)
	}
	if _, err := os.Stat(cfg.IndexFile); err != nil {
		return noInput(err)
	}
	db, err := corpus.OpenConfig(cfg)
	if err != nil {
		return noInput(err)
	}
	defer db.Close()
	for _, name := range names {
		site, err := db.ResolveSet(ctx, name)
		if err != nil {
			return noInput(fmt.Errorf("set %s: %w", name, err))
		}
		r, err := db.Sections(ctx, question, corpus.SectionOptions{Set: site, KeptOnly: true})
		var file *fs.PathError
		if errors.As(err, &file) {
			return repl.WithExitCode(exitIO, err)
		}
		if err != nil {
			return noInput(err)
		}
		f.add(name, r.Keywords, r.Sections)
	}
	return nil
}

// knowledge asks the records and observations of the knowledge base.
func (f *found) knowledge(ctx context.Context, question string) error {
	kb, err := knowledge.Open(kbPath)
	if err != nil {
		return err
	}
	defer kb.Close()
	r, err := kb.Sections(ctx, question, knowledge.SectionOptions{})
	if err != nil {
		return err
	}
	f.add("kb", r.Keywords, r.Sections)
	return nil
}
