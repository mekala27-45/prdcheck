// Package export renders a review report as Markdown, escaped HTML
// with no scripts, or JSON.
package export

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/mekala27-45/prdcheck/internal/model"
)

// Markdown renders the report for a pull request comment or a doc.
func Markdown(rep *model.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# PRD review: %s\n\n", rep.Title)
	fmt.Fprintf(&b, "Readiness score %d of 100, grade %s, verdict: %s.\n\n",
		rep.Score, rep.Grade, rep.Verdict)
	fmt.Fprintf(&b, "%d blockers, %d majors, %d minors across %d words.\n\n",
		rep.Blockers, rep.Majors, rep.Minors, rep.Words)
	b.WriteString("## Section coverage\n\n| Section | Status | Words |\n| --- | --- | --- |\n")
	for _, c := range rep.Coverage {
		fmt.Fprintf(&b, "| %s | %s | %d |\n", c.Kind, c.Status, c.Words)
	}
	b.WriteString("\n## Issues\n\n")
	if len(rep.Issues) == 0 {
		b.WriteString("No issues found. The document is ready to build from.\n")
	}
	for _, is := range rep.Issues {
		loc := is.Section
		if is.Line > 0 {
			loc = fmt.Sprintf("%s, line %d", is.Section, is.Line)
		}
		fmt.Fprintf(&b, "- **%s** (%s, %s): %s\n", is.Rule, is.Severity, loc, is.Message)
		if is.Evidence != "" {
			fmt.Fprintf(&b, "  Evidence: %s\n", is.Evidence)
		}
		fmt.Fprintf(&b, "  Fix: %s\n", is.Fix)
	}
	return b.String()
}

// HTML renders a standalone report page. All document text is
// escaped and the page carries no scripts.
func HTML(rep *model.Report) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	fmt.Fprintf(&b, "<title>PRD review: %s</title>\n", html.EscapeString(rep.Title))
	b.WriteString("<style>body{font-family:system-ui,sans-serif;margin:2rem auto;max-width:52rem;padding:0 1rem;line-height:1.5}" +
		".blocker{border-left:4px solid #c0392b}.major{border-left:4px solid #e67e22}.minor{border-left:4px solid #b7950b}" +
		".issue{padding:.5rem 1rem;margin:.75rem 0;background:#fafafa}code{background:#eee;padding:.1rem .3rem}</style>\n</head>\n<body>\n")
	fmt.Fprintf(&b, "<h1>PRD review: %s</h1>\n", html.EscapeString(rep.Title))
	fmt.Fprintf(&b, "<p>Readiness score <strong>%d of 100</strong>, grade %s, verdict: %s. %d blockers, %d majors, %d minors.</p>\n",
		rep.Score, rep.Grade, html.EscapeString(rep.Verdict), rep.Blockers, rep.Majors, rep.Minors)
	b.WriteString("<h2>Section coverage</h2>\n<ul>\n")
	for _, c := range rep.Coverage {
		fmt.Fprintf(&b, "<li>%s: %s (%d words)</li>\n", html.EscapeString(c.Kind), c.Status, c.Words)
	}
	b.WriteString("</ul>\n<h2>Issues</h2>\n")
	if len(rep.Issues) == 0 {
		b.WriteString("<p>No issues found. The document is ready to build from.</p>\n")
	}
	for _, is := range rep.Issues {
		fmt.Fprintf(&b, "<div class=\"issue %s\"><p><strong>%s</strong> (%s, %s)</p><p>%s</p>",
			is.Severity, html.EscapeString(is.Rule), is.Severity,
			html.EscapeString(is.Section), html.EscapeString(is.Message))
		if is.Evidence != "" {
			fmt.Fprintf(&b, "<p>Evidence: <code>%s</code></p>", html.EscapeString(is.Evidence))
		}
		fmt.Fprintf(&b, "<p>Fix: %s</p></div>\n", html.EscapeString(is.Fix))
	}
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

// JSON renders the report for pipeline consumption.
func JSON(rep *model.Report) (string, error) {
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}

// Text renders the terminal summary.
func Text(rep *model.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", rep.Title)
	fmt.Fprintf(&b, "Readiness %d of 100, grade %s, verdict: %s\n", rep.Score, rep.Grade, rep.Verdict)
	fmt.Fprintf(&b, "%d blockers, %d majors, %d minors, %d words\n\n",
		rep.Blockers, rep.Majors, rep.Minors, rep.Words)
	for _, is := range rep.Issues {
		loc := is.Section
		if is.Line > 0 {
			loc = fmt.Sprintf("%s line %d", is.Section, is.Line)
		}
		fmt.Fprintf(&b, "[%s] %s (%s)\n  %s\n", strings.ToUpper(string(is.Severity)), is.Rule, loc, is.Message)
		if is.Evidence != "" {
			fmt.Fprintf(&b, "  Evidence: %s\n", is.Evidence)
		}
		fmt.Fprintf(&b, "  Fix: %s\n", is.Fix)
	}
	if len(rep.Issues) == 0 {
		b.WriteString("No issues found.\n")
	}
	return b.String()
}
