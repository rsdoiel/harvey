package harvey

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/rsdoiel/passage"
)

const (
	passageBudget = 1500 // tokens of passages in one prompt
	passageTokens = 1000 // the most one passage may be
	perDocument   = 2    // the most passages from one document
	candidates    = 30   // the most passages that are considered
)

// Why a candidate was left out.
const (
	reasonBudget   = "over the budget"
	reasonDocument = "the document already has its share"
)

// excerpt is a part of a document that may be shown to the model, and where it
// was found: a set or the knowledge base.
type excerpt struct {
	passage.Section
	Source string
}

// block is a passage as the model is shown it, numbered n.
func (p excerpt) block(n int) string {
	title := p.Title
	if p.Heading != "" && p.Heading != title {
		title = strings.TrimPrefix(title+" — "+p.Heading, " — ")
	}
	return fmt.Sprintf("[%d] %s\n%s\n%s\n\n", n, p.Ref, title, p.Text)
}

// tokens estimates how many tokens s is, at four bytes to a token.
func tokens(s string) int { return (len(s) + 3) / 4 }

// anchor is a heading as it is written in a reference.
func anchor(heading string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(heading), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), "-")
}

// trim keeps a passage's text within passageTokens: the run of paragraphs with
// the most of the words.
func trim(list []string, text string) string {
	limit := passageTokens * 4
	if len(text) <= limit {
		return text
	}
	paragraphs := strings.Split(text, "\n\n")
	best, most := "", -1
	for i := range paragraphs {
		run := paragraphs[i]
		for _, next := range paragraphs[i+1:] {
			if len(run)+2+len(next) > limit {
				break
			}
			run += "\n\n" + next
		}
		if len(run) > limit {
			run = strings.ToValidUTF8(run[:limit], "")
		}
		have := passage.Words(run)
		n := 0
		for _, w := range list {
			if slices.Contains(have, w) {
				n++
			}
		}
		if n > most {
			best, most = run, n
		}
	}
	return best
}

// rank orders passages among themselves, so that what came from different
// places can be compared, takes the best of them and cuts long ones.
func rank(list []string, pool []excerpt) []excerpt {
	source := map[passage.Section]string{}
	sections := make([]passage.Section, len(pool))
	for i, p := range pool {
		sections[i], source[p.Section] = p.Section, p.Source
	}
	best := passage.Rank(list, sections)
	var out []excerpt
	for _, s := range best[:min(len(best), candidates)] {
		p := excerpt{s, source[s]}
		p.Text = trim(list, p.Text)
		out = append(out, p)
	}
	return out
}

// choose takes ranked passages, best first, while they fit the budget.
func choose(ranked []excerpt, budget int) (chosen []excerpt, left []leftOut) {
	used, from := 0, map[string]int{}
	for _, p := range ranked {
		size := tokens(p.block(len(chosen) + 1))
		switch {
		case from[p.Doc] >= perDocument:
			left = append(left, leftOut{p.Ref, reasonDocument})
		case used+size > budget:
			left = append(left, leftOut{p.Ref, reasonBudget})
		default:
			chosen, used = append(chosen, p), used+size
			from[p.Doc]++
		}
	}
	return chosen, left
}
