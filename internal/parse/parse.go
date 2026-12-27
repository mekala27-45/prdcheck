// Package parse turns Markdown PRD text into sections classified by
// heading, with bullets, word counts, and line numbers preserved so
// every finding can point at evidence.
package parse

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mekala27-45/prdcheck/internal/model"
)

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	bulletRe  = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?(.*)$`)
)

// Refusal carries every problem found in input that cannot be
// reviewed, so the caller can list them all at once.
type Refusal struct {
	Problems []string
}

func (r *Refusal) Error() string {
	return "refused: " + strings.Join(r.Problems, "; ")
}

// Parse reads Markdown text into a Document. Input that is empty,
// binary, heading free, or too short to review is refused with every
// problem named instead of a partial review.
func Parse(text string) (*model.Document, error) {
	var problems []string
	if strings.TrimSpace(text) == "" {
		problems = append(problems, "input is empty")
	}
	if !utf8.ValidString(text) || strings.ContainsRune(text, '\x00') {
		problems = append(problems, "input looks binary, expected Markdown text")
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	words := len(strings.Fields(text))
	headings := 0
	for _, line := range lines {
		if headingRe.MatchString(line) {
			headings++
		}
	}
	if headings == 0 && len(problems) == 0 {
		problems = append(problems, "no Markdown headings found, sections cannot be located")
	}
	if words > 0 && words < 40 {
		problems = append(problems, fmt.Sprintf("document is %d words, below the 40 word review floor", words))
	}
	if len(problems) > 0 {
		return nil, &Refusal{Problems: problems}
	}

	doc := &model.Document{Lines: lines, Words: words}
	var cur *model.Section
	inFence := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
		}
		if !inFence {
			if m := headingRe.FindStringSubmatch(line); m != nil {
				level := len(m[1])
				title := strings.TrimSpace(m[2])
				if level == 1 && doc.Title == "" {
					doc.Title = title
					cur = nil
					continue
				}
				doc.Sections = append(doc.Sections, model.Section{
					Kind: Classify(title), Title: title, Level: level, Line: i + 1,
				})
				cur = &doc.Sections[len(doc.Sections)-1]
				continue
			}
		}
		if cur == nil {
			// Preamble before the first section heading still counts
			// as overview text so owner and status lines are found.
			if strings.TrimSpace(line) == "" {
				continue
			}
			doc.Sections = append(doc.Sections, model.Section{
				Kind: model.KindOverview, Title: "Preamble", Level: 2, Line: i + 1,
			})
			cur = &doc.Sections[len(doc.Sections)-1]
		}
		cur.Lines = append(cur.Lines, line)
		if m := bulletRe.FindStringSubmatch(line); m != nil && !inFence {
			cur.Bullets = append(cur.Bullets, strings.TrimSpace(m[1]))
		} else if !inFence && len(cur.Bullets) > 0 && len(line) > 0 &&
			(line[0] == ' ' || line[0] == '\t') && strings.TrimSpace(line) != "" {
			// Wrapped bullet text belongs to the bullet above it, so a
			// Given When Then criterion split across lines stays whole.
			cur.Bullets[len(cur.Bullets)-1] += " " + strings.TrimSpace(line)
		}
	}
	if doc.Title == "" {
		doc.Title = "Untitled PRD"
	}
	for i := range doc.Sections {
		s := &doc.Sections[i]
		s.Text = strings.Join(s.Lines, "\n")
		s.Words = len(strings.Fields(s.Text))
	}
	return doc, nil
}

// Classify maps a heading title to a section kind. Order matters:
// out of scope is tested before scope, and acceptance before goals,
// so compound headings land in the more specific bucket.
func Classify(title string) string {
	t := normalize(title)
	switch {
	case containsAny(t, "out of scope", "non goal", "nongoal", "not in scope", "excluded"):
		return model.KindOutOfScope
	case containsAny(t, "acceptance", "definition of done", "done criteria"):
		return model.KindAcceptance
	case containsAny(t, "edge case", "error case", "failure mode", "corner case"):
		return model.KindEdgeCases
	case containsAny(t, "success metric", "metric", "kpi", "measurement", "key result"):
		return model.KindMetrics
	case containsAny(t, "dependenc", "integration", "third party", "external service"):
		return model.KindDependencies
	case containsAny(t, "privacy", "security", "compliance", "data handling"):
		return model.KindPrivacy
	case containsAny(t, "rollout", "launch", "release plan", "go to market", "migration plan"):
		return model.KindRollout
	case containsAny(t, "risk", "open question", "assumption"):
		return model.KindRisks
	case containsAny(t, "persona", "target user", "audience", "user segment", "who is this for", "users"):
		return model.KindUsers
	case containsAny(t, "goal", "objective", "outcome", "problem", "opportunity", "why"):
		return model.KindGoals
	case containsAny(t, "scope", "requirement", "feature", "solution", "proposal", "user stor", "functional"):
		return model.KindScope
	case containsAny(t, "overview", "summary", "background", "context", "introduction", "tl dr"):
		return model.KindOverview
	default:
		return model.KindOther
	}
}

// normalize lowercases, folds punctuation to spaces, and collapses
// runs of whitespace so heading matching is spelling tolerant.
func normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
