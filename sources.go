package harvey

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/knowledge"
	"github.com/rsdoiel/passage"
	"github.com/rsdoiel/repl"
)

// kbPath is the knowledge base, in the current directory.
var kbPath = filepath.Join("agents", "knowledge.db")

// hitsPerSource is how many search hits are read from each set, and from the
// knowledge base.
const hitsPerSource = 10

// found is what the searches gave: the searches made and the passages of what
// they hit.
type found struct {
	searches []searchData
	passages []excerpt
}

// hasMaterial reports whether there is anything to search.
func hasMaterial(cfg config) bool {
	_, err := os.Stat(kbPath)
	return len(cfg.Sets) > 0 || !errors.Is(err, fs.ErrNotExist)
}

// search looks in the named index sets and the knowledge base for any of the
// words.
func search(ctx context.Context, cfg config, list []string) (found, error) {
	var f found
	query := passage.Query(list)
	if len(cfg.Sets) > 0 {
		if err := f.sets(ctx, cfg.Sets, query); err != nil {
			return f, err
		}
	}
	if _, err := os.Stat(kbPath); !errors.Is(err, fs.ErrNotExist) {
		if err := f.knowledge(query); err != nil {
			return f, repl.WithExitCode(exitData, fmt.Errorf("%s: %w", kbPath, err))
		}
	}
	return f, nil
}

// add cuts a document into sections and adds each as a passage. ref names the
// document.
func (f *found) add(source, ref, title, text string) {
	d := passage.Split(text)
	if d.Title != "" {
		title = d.Title
	}
	seen := map[string]int{}
	for _, part := range d.Parts {
		p := passage.Section{Ref: ref, Doc: ref, Title: title, Heading: part.Heading, Text: part.Body}
		if part.Heading != "" {
			slug := anchor(part.Heading)
			if seen[slug]++; seen[slug] > 1 {
				slug = fmt.Sprintf("%s-%d", slug, seen[slug])
			}
			p.Ref += "#" + slug
		}
		if p.Text != "" {
			f.passages = append(f.passages, excerpt{p, source})
		}
	}
}

// sets searches each cmarkfind index set. A collection's page is read from its
// file; a page of another kind of set is only the text the search gave.
func (f *found) sets(ctx context.Context, names []string, query string) error {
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
		f.searches = append(f.searches, searchData{Source: name, Query: query})
		r, err := db.SearchWith(ctx, query, corpus.SearchOptions{Set: site, Limit: hitsPerSource, KeptOnly: true})
		if err != nil {
			return noInput(err)
		}
		for _, h := range r.Hits {
			path, err := db.CollectionFile(ctx, h.Address)
			if err != nil {
				f.add(name, h.Address, h.Title, h.Snippet)
				continue
			}
			text, err := os.ReadFile(path)
			if errors.Is(err, fs.ErrNotExist) {
				continue // removed since the set was built
			}
			if err != nil {
				return repl.WithExitCode(exitIO, err)
			}
			f.add(name, h.Address, h.Title, string(text))
		}
	}
	return nil
}

// knowledge searches the records and observations of the knowledge base.
func (f *found) knowledge(query string) error {
	kb, err := knowledge.Open(kbPath)
	if err != nil {
		return err
	}
	defer kb.Close()
	f.searches = append(f.searches, searchData{Source: "kb", Query: query})
	r, err := kb.SearchScoped(query, knowledge.SearchScope{
		Kinds: []string{"records", "observations"}, Limit: hitsPerSource})
	if err != nil {
		return err
	}
	for _, hit := range r.Results {
		switch hit.SourceType {
		case "record":
			rec, err := kb.RecordByID(hit.SourceID)
			if err != nil {
				return err
			}
			// A design or plan is cited as harvey/DS-0001, not DR-DS-0001.
			ref := strings.NewReplacer("/DR-DS-", "/DS-", "/DR-PL-", "/PL-").Replace(hit.Ref)
			f.add("kb", ref, rec.Title, rec.Body)
		case "observation":
			o, err := kb.ObservationByID(hit.SourceID)
			if err != nil {
				return err
			}
			ref := fmt.Sprintf("kb observation %d", o.ID)
			f.passages = append(f.passages, excerpt{passage.Section{Ref: ref, Doc: ref, Title: hit.Label, Text: o.Body}, "kb"})
		}
	}
	return nil
}
