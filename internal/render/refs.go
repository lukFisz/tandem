package render

import (
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/lukFisz/tandem/internal/domain"
)

// This file is the Go twin of web/src/refs/ids.ts: the page shows ids the agent mentions (t_3, b_7, …)
// as chips with the item's title, and the decision document, which has no threads or blocks to point
// at, replaces them with “title”. Keep the tokenizer and the titles in sync with ids.ts.

// codeOrID finds, leftmost first, a backtick run (a code span opener), a URL, or an id candidate.
// RE2 has no lookbehind or backreferences, so resolveIDs checks the id's surroundings and finds the
// code span's closing run by hand.
var codeOrID = regexp.MustCompile("(`+)|([a-zA-Z][\\w+.-]*://\\S+)|((?:st|t|b|o|q|p)_\\d+)")

// resolveIDs replaces every id titles knows with “title”. An id is a whole word that is not part of
// a path, file name or hyphenated word (as in ids.ts); ids in code spans, URLs and fenced code
// blocks, and ids the session does not know, stay as written.
func resolveIDs(md string, titles map[string]string) string {
	lines := strings.Split(md, "\n")
	fence := ""
	var prose []string // consecutive lines outside fences, resolved together so code spans may wrap
	var out []string
	flush := func() {
		if len(prose) > 0 {
			out = append(out, resolveInline(strings.Join(prose, "\n"), titles))
			prose = nil
		}
	}
	for _, line := range lines {
		t := strings.TrimLeft(line, " ")
		indented := len(line)-len(t) > 3
		switch {
		case fence != "":
			if !indented && strings.HasPrefix(t, fence) {
				fence = ""
			}
			out = append(out, line)
		case !indented && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")):
			flush()
			fence = t[:3]
			out = append(out, line)
		default:
			prose = append(prose, line)
		}
	}
	flush()
	return strings.Join(out, "\n")
}

func resolveInline(s string, titles map[string]string) string {
	var b strings.Builder
	last, pos := 0, 0
	for pos < len(s) {
		m := codeOrID.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			break
		}
		start, end := pos+m[0], pos+m[1]
		switch {
		case m[2] >= 0: // a backtick run: skip to the matching run, or past this one if unclosed
			run := s[start:end]
			if close := closingRun(s[end:], run); close >= 0 {
				end += close + len(run)
			}
		case m[4] >= 0: // a URL stays as written
		default:
			if title, ok := titles[s[start:end]]; ok && isWholeID(s, start, end) {
				b.WriteString(s[last:start])
				b.WriteString("“" + title + "”")
				last = end
			}
		}
		pos = end
	}
	b.WriteString(s[last:])
	return b.String()
}

// closingRun returns the offset in s of the first backtick run exactly as long as run, or -1.
func closingRun(s, run string) int {
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		if j-i == len(run) {
			return i
		}
		i = j
	}
	return -1
}

// isWholeID mirrors ids.ts: no word char, '/', '.' or '-' right before the id, and no word char or a
// '.', '/', '-' followed by a word char right after it.
func isWholeID(s string, start, end int) bool {
	if start > 0 && (isWord(s[start-1]) || strings.IndexByte("/.-", s[start-1]) >= 0) {
		return false
	}
	if end < len(s) {
		if isWord(s[end]) {
			return false
		}
		if strings.IndexByte("./-", s[end]) >= 0 && end+1 < len(s) && isWord(s[end+1]) {
			return false
		}
	}
	return true
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// idTitles maps every id a chip can show to its title, as idTitles in ids.ts: stages, threads,
// blocks, variant options, questions (in threads and on stage pages) and their options, processes.
func idTitles(s *domain.State) map[string]string {
	titles := map[string]string{}
	questions := func(msgs []domain.Message) {
		for _, m := range msgs {
			if m.Question == nil {
				continue
			}
			titles[m.Question.ID] = titleLine(m.Text)
			for _, o := range m.Question.Options {
				titles[o.ID] = o.Title
			}
		}
	}
	for _, st := range s.Stages {
		titles[st.ID] = st.Title
		questions(st.Messages)
	}
	for _, t := range s.Threads {
		titles[t.ID] = t.Title
		questions(t.Messages)
	}
	for _, b := range s.Blocks {
		titles[b.ID] = blockTitle(b)
		if b.Variants != nil {
			for _, o := range b.Variants.Options {
				titles[o.ID] = o.Title
			}
		}
	}
	for _, p := range s.Processes {
		titles[p.ID] = p.Cmd
	}
	return titles
}

// blockTitle names a block as blockTitle in ids.ts does: a file or a document read from a file by
// name:lines, a note or a document from stdin by its first line, code by its number and language,
// variants by their title.
func blockTitle(b *domain.Block) string {
	switch b.Kind {
	case domain.KindFile, domain.KindMarkdown:
		if b.Path == "" {
			return orDefault(titleLine(b.Text), "Document")
		}
		name := path.Base(b.Path)
		if b.LineCount == 0 {
			return name
		}
		first := max(b.FirstLine, 1)
		return name + ":" + strconv.Itoa(first) + "-" + strconv.Itoa(first+b.LineCount-1)
	case domain.KindCode:
		title := "code " + strings.TrimPrefix(b.ID, "b_")
		if b.Lang != "" {
			title += " (" + b.Lang + ")"
		}
		return title
	case domain.KindVariants:
		if b.Variants != nil && b.Variants.Title != "" {
			return b.Variants.Title
		}
		return "Variants"
	default:
		return orDefault(titleLine(b.Text), "Note")
	}
}

func titleLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(line)
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
