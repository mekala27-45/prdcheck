// Package model holds the shared types for a parsed product
// requirements document and the review produced from it.
package model

// Section kinds recognised by the parser. A heading maps to exactly
// one kind; unrecognised headings land in KindOther and still count
// toward document length and the vague language scan.
const (
	KindOverview     = "overview"
	KindGoals        = "goals"
	KindUsers        = "users"
	KindScope        = "scope"
	KindOutOfScope   = "out of scope"
	KindMetrics      = "metrics"
	KindAcceptance   = "acceptance criteria"
	KindEdgeCases    = "edge cases"
	KindDependencies = "dependencies"
	KindRisks        = "risks"
	KindPrivacy      = "privacy"
	KindRollout      = "rollout"
	KindOther        = "other"
)

// RequiredKinds lists the sections a reviewable PRD must carry, in
// the order a reader expects them. Out of scope is checked separately
// because it can also live as a paragraph inside the scope section.
var RequiredKinds = []string{
	KindGoals, KindUsers, KindScope, KindMetrics, KindAcceptance,
	KindEdgeCases, KindDependencies, KindRisks, KindPrivacy, KindRollout,
}

// Section is one headed block of the document.
type Section struct {
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Level   int      `json:"level"`
	Line    int      `json:"line"`
	Words   int      `json:"words"`
	Bullets []string `json:"bullets,omitempty"`
	Lines   []string `json:"-"`
	Text    string   `json:"-"`
}

// Document is a parsed PRD.
type Document struct {
	Title    string    `json:"title"`
	Sections []Section `json:"sections"`
	Lines    []string  `json:"-"`
	Words    int       `json:"words"`
}

// Section returns the first section of the given kind, or nil.
func (d *Document) Section(kind string) *Section {
	for i := range d.Sections {
		if d.Sections[i].Kind == kind {
			return &d.Sections[i]
		}
	}
	return nil
}

// Severity ranks an issue. Blockers stop a build from starting,
// majors cause rework mid build, minors are polish.
type Severity string

const (
	Blocker Severity = "blocker"
	Major   Severity = "major"
	Minor   Severity = "minor"
)

// Issue is one finding with the evidence line and a concrete fix.
type Issue struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Section  string   `json:"section"`
	Line     int      `json:"line,omitempty"`
	Evidence string   `json:"evidence,omitempty"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix"`
}

// Coverage is the per section presence report.
type Coverage struct {
	Kind   string `json:"kind"`
	Status string `json:"status"` // present, thin, or missing
	Words  int    `json:"words"`
}

// Report is the full review of one document.
type Report struct {
	Title    string     `json:"title"`
	Words    int        `json:"words"`
	Score    int        `json:"score"`
	Grade    string     `json:"grade"`
	Verdict  string     `json:"verdict"` // ready, ready with fixes, not ready
	Blockers int        `json:"blockers"`
	Majors   int        `json:"majors"`
	Minors   int        `json:"minors"`
	Coverage []Coverage `json:"coverage"`
	Issues   []Issue    `json:"issues"`
}
