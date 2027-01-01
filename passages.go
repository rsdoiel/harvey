package harvey

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	passageBudget = 4000 // tokens of passages in one prompt
	passageTokens = 1000 // the most one passage may be
	perDocument   = 2    // the most passages from one document
	candidates    = 30   // the most passages that are considered
)

// Why a candidate was left out.
const (
	reasonBudget   = "over the budget"
	reasonDocument = "the document already has its share"
)

// passage is a part of a document that may be shown to the model.
type passage struct {
	Ref    string // where it is from, as the answer names it
	Doc    string // the document it is part of
	Source string // the set or knowledge base it was found in
	Title  string // the document's title, and the section's heading
	Text   string
}

// block is a passage as the model is shown it, numbered n.
func (p passage) block(n int) string {
	return fmt.Sprintf("[%d] %s\n%s\n%s\n\n", n, p.Ref, p.Title, p.Text)
}

// tokens estimates how many tokens s is, at four bytes to a token.
func tokens(s string) int { return (len(s) + 3) / 4 }

// commonWords say nothing about what a question is about.
var commonWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a about after all also am an and any are as at be because
		been before being but by can could did do does don each for from get goes had has have
		he her here him his how i if in into is it its just let many may me might more most much
		must my no nor not now of off on once one only or other our out over own say says she
		should so some such t than that the their them then there these they this those through
		to too under until up us use used very was we were what when where which while who whom
		why will with would you your`) {
		commonWords[w] = true
	}
}

// words splits text into lower case words of letters and digits.
func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// queryWords are the words of a question that are searched for, each once.
func queryWords(question string) []string {
	var list []string
	for _, w := range words(question) {
		if len(w) > 1 && !commonWords[w] && !slices.Contains(list, w) {
			list = append(list, w)
		}
	}
	return list
}

// orQuery finds what has any of the words. Quoted, no word is an operator.
func orQuery(list []string) string {
	quoted := make([]string, len(list))
	for i, w := range list {
		quoted[i] = `"` + w + `"`
	}
	return strings.Join(quoted, " OR ")
}

type section struct{ Heading, Body string }

var (
	headingLine = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]+(.*?)[ \t#]*$`)
	fenceLine   = regexp.MustCompile("^ {0,3}(```|~~~)")
	// labelLine is a bold label that opens a paragraph, as in decision records.
	labelLine = regexp.MustCompile(`^\*\*([^*]+?)(?:[.:]\*\*|\*\*[.:])[ \t]*`)
)

// sections cuts Markdown at its headings and bold paragraph labels, and gives
// the front matter's title. A section with no text is left out.
func sections(src string) (title string, list []section) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if rest, ok := strings.CutPrefix(src, "---\n"); ok {
		if front, body, ok := strings.Cut(rest, "\n---"); ok {
			for _, line := range strings.Split(front, "\n") {
				if v, ok := strings.CutPrefix(line, "title:"); ok {
					title = strings.Trim(strings.TrimSpace(v), `"'`)
				}
			}
			_, src, _ = strings.Cut(body, "\n")
		}
	}
	var heading, fence string
	var lines []string
	blank := true // a label counts only at the start of a paragraph
	flush := func() {
		if text := strings.TrimSpace(strings.Join(lines, "\n")); text != "" {
			list = append(list, section{heading, text})
		}
		lines = nil
	}
	for _, line := range strings.Split(src, "\n") {
		if m := fenceLine.FindStringSubmatch(line); m != nil {
			if fence == "" {
				fence = m[1]
			} else if fence == m[1] {
				fence = ""
			}
		}
		if fence == "" {
			if m := headingLine.FindStringSubmatch(line); m != nil {
				flush()
				heading, blank = m[1], true
				continue
			}
			if m := labelLine.FindStringSubmatch(line); m != nil && blank {
				flush()
				heading, line = m[1], line[len(m[0]):]
			}
		}
		lines = append(lines, line)
		blank = strings.TrimSpace(line) == ""
	}
	flush()
	return title, list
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
		have := words(run)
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

// rank orders passages by BM25 over the words, among themselves, so that what
// came from different places can be compared. A passage with none of the words
// in its own text is left out, whatever its title says, and long ones are cut.
func rank(list []string, pool []passage) []passage {
	const k, b = 1.2, 0.75
	count := make([]map[string]int, len(pool))
	length := make([]int, len(pool))
	found := map[string]int{} // how many passages have each word
	total := 0
	for i, p := range pool {
		count[i] = map[string]int{}
		all := words(p.Title + " " + p.Text)
		length[i], total = len(all), total+len(all)
		for _, w := range all {
			if slices.Contains(list, w) {
				if count[i][w]++; count[i][w] == 1 {
					found[w]++
				}
			}
		}
	}
	type scored struct {
		p     passage
		score float64
	}
	var hits []scored
	for i, p := range pool {
		score := 0.0
		for _, w := range list {
			f := float64(count[i][w])
			if f == 0 {
				continue
			}
			idf := math.Log(1 + (float64(len(pool)-found[w])+0.5)/(float64(found[w])+0.5))
			mean := float64(total) / float64(len(pool))
			score += idf * f * (k + 1) / (f + k*(1-b+b*float64(length[i])/mean))
		}
		if score > 0 && slices.ContainsFunc(words(p.Text), func(w string) bool { return slices.Contains(list, w) }) {
			p.Text = trim(list, p.Text)
			hits = append(hits, scored{p, score})
		}
	}
	slices.SortStableFunc(hits, func(x, y scored) int { return cmp.Compare(y.score, x.score) })
	var out []passage
	for _, h := range hits[:min(len(hits), candidates)] {
		out = append(out, h.p)
	}
	return out
}

// choose takes ranked passages, best first, while they fit the budget.
func choose(ranked []passage, budget int) (chosen []passage, left []leftOut) {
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
