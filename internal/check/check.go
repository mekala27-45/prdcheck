// Package check runs the review rules over a parsed PRD: missing or
// thin sections, unmeasurable goals and metrics, untestable
// acceptance criteria, vague language, placeholders, and the
// operational gaps (privacy, rollout, dependencies, risks) that
// usually surface mid build. Every issue carries a concrete fix.
package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/mekala27-45/prdcheck/internal/model"
)

// vagueTerms read as commitments but cannot be verified. The list is
// deliberately conservative: each term has a measurable replacement.
var vagueTerms = []string{
	"asap", "as needed", "as soon as possible", "appropriate", "appropriately",
	"best in class", "drastically", "easy", "easily", "etc", "eventually",
	"fast", "intuitive", "many", "maybe", "probably", "quickly", "robust",
	"scalable", "seamless", "seamlessly", "several", "significantly", "simple",
	"simply", "soon", "user friendly", "various", "world class",
}

// untestableTerms are the vague terms that also sink an acceptance
// criterion, plus quality adjectives with no threshold attached.
var untestableTerms = append(append([]string{}, vagueTerms...),
	"correctly", "properly", "smooth", "smoothly", "well", "good", "nice",
	"modern", "clean", "flexible", "powerful", "efficient", "reliable",
)

var placeholderRe = regexp.MustCompile(`(?i)\b(TBD|TODO|FIXME|XXX|lorem ipsum)\b|\[insert[^\]]*\]|\{\{[^}]*\}\}`)

var digitRe = regexp.MustCompile(`\d`)

// edgeCategories are the failure shapes an edge case section should
// cover. Each maps to the words that prove coverage.
var edgeCategories = []struct {
	Name  string
	Words []string
}{
	{"empty state", []string{"empty", "no results", "no data", "zero"}},
	{"error handling", []string{"error", "failure", "fails", "failed"}},
	{"offline or network loss", []string{"offline", "network", "disconnect", "connection"}},
	{"permission denied", []string{"permission", "denied", "unauthorized", "access"}},
	{"duplicate input", []string{"duplicate", "twice", "double", "repeat"}},
	{"limits and maximums", []string{"limit", "maximum", "max ", "cap", "exceed"}},
	{"invalid input", []string{"invalid", "malformed", "wrong format"}},
	{"timeout and slowness", []string{"timeout", "slow", "latency", "delay"}},
}

var sectionFixes = map[string]string{
	model.KindGoals:        "Add a Goals section naming the user problem and a measurable outcome, for example: raise weekly active savers from 40 percent to 55 percent within one quarter.",
	model.KindUsers:        "Add a Users section with named personas, their current workaround, and how often the problem hits them.",
	model.KindScope:        "Add a Scope section listing what ships in this release as numbered requirements.",
	model.KindMetrics:      "Add a Success metrics section with a baseline, a numeric target, and a measurement window for each metric.",
	model.KindAcceptance:   "Add Acceptance criteria as Given When Then statements an engineer can turn into tests without asking follow up questions.",
	model.KindEdgeCases:    "Add an Edge cases section covering empty state, errors, offline behaviour, permissions, duplicates, and limits.",
	model.KindDependencies: "Add a Dependencies section naming each external system, its owner, and the fallback when it is unavailable.",
	model.KindRisks:        "Add a Risks section pairing each risk with a mitigation and an early warning signal.",
	model.KindPrivacy:      "Add a Privacy section covering what personal data is collected, consent, retention period, and deletion path.",
	model.KindRollout:      "Add a Rollout section with phased exposure percentages, monitoring, and a rollback trigger.",
}

var blockerKinds = map[string]bool{
	model.KindGoals: true, model.KindUsers: true, model.KindScope: true,
	model.KindMetrics: true, model.KindAcceptance: true,
}

// Review runs every rule and returns the scored report. Output order
// is deterministic: blockers first, then majors, then minors, each
// group in rule order.
func Review(doc *model.Document) *model.Report {
	var issues []model.Issue
	add := func(rule string, sev model.Severity, section string, line int, evidence, msg, fix string) {
		issues = append(issues, model.Issue{
			Rule: rule, Severity: sev, Section: section, Line: line,
			Evidence: trimEvidence(evidence), Message: msg, Fix: fix,
		})
	}

	// Missing and thin required sections.
	for _, kind := range model.RequiredKinds {
		s := doc.Section(kind)
		if s == nil {
			sev := model.Major
			if blockerKinds[kind] {
				sev = model.Blocker
			}
			add("missing-section", sev, kind, 0, "",
				fmt.Sprintf("No %s section. Reviewers and engineers have to guess this part.", kind),
				sectionFixes[kind])
		} else if s.Words < 12 {
			add("thin-section", model.Major, kind, s.Line, s.Title,
				fmt.Sprintf("The %s section is %d words. That is a heading, not a specification.", kind, s.Words),
				sectionFixes[kind])
		}
	}

	// Placeholders anywhere in the document.
	for i, line := range doc.Lines {
		if placeholderRe.MatchString(line) {
			add("placeholder", model.Blocker, sectionAt(doc, i+1), i+1, line,
				"Placeholder text left in the document. The decision behind it is still open.",
				"Replace the placeholder with the decision, or move it to Risks as an open question with an owner and a date.")
		}
	}

	// Vague language outside acceptance criteria, which get their own
	// stricter rule below.
	for _, s := range doc.Sections {
		if s.Kind == model.KindAcceptance {
			continue
		}
		for j, line := range s.Lines {
			if terms := matchTerms(line, vagueTerms); len(terms) > 0 {
				add("vague-language", model.Minor, s.Kind, s.Line+1+j, line,
					fmt.Sprintf("Vague wording (%s) reads as a commitment but cannot be verified.", strings.Join(terms, ", ")),
					"Replace each vague term with a number, a named owner, or a date.")
			}
		}
	}

	// Goals must carry a measurable outcome.
	if s := doc.Section(model.KindGoals); s != nil && s.Words >= 12 && !digitRe.MatchString(s.Text) {
		add("goals-no-measure", model.Major, model.KindGoals, s.Line, firstLine(s),
			"Goals name no number, percentage, or date, so success cannot be judged after launch.",
			"Attach a measurable outcome to each goal, for example a rate, a count, or a deadline.")
	}

	// A generic audience is no audience.
	if s := doc.Section(model.KindUsers); s != nil && s.Words >= 12 {
		lower := strings.ToLower(s.Text)
		if containsAny(lower, "everyone", "anyone", "all users", "every user", "general public") {
			add("users-generic", model.Major, model.KindUsers, s.Line, firstLine(s),
				"The audience is everyone, which means scope and priority calls have no tie breaker.",
				"Name the primary persona, their job to be done, and who is explicitly not served in this release.")
		} else if len(s.Bullets) == 0 {
			add("users-no-personas", model.Minor, model.KindUsers, s.Line, firstLine(s),
				"Users are described in prose with no persona list to design or test against.",
				"List each persona as a bullet with role, frequency of the problem, and current workaround.")
		}
	}

	// Scope without non goals invites creep.
	if doc.Section(model.KindOutOfScope) == nil {
		scopeText := ""
		if s := doc.Section(model.KindScope); s != nil {
			scopeText = strings.ToLower(s.Text)
		}
		if !containsAny(scopeText, "out of scope", "non-goal", "non goal", "not included", "excluded") {
			add("scope-no-nongoals", model.Major, model.KindScope, 0, "",
				"No out of scope list. Every adjacent request becomes a scope argument during the build.",
				"Add an Out of scope section naming the tempting adjacent work this release will not do.")
		}
	}

	// Metrics need baseline, target, and window.
	if s := doc.Section(model.KindMetrics); s != nil && s.Words >= 12 {
		lower := strings.ToLower(s.Text)
		if !digitRe.MatchString(s.Text) {
			add("metrics-no-target", model.Blocker, model.KindMetrics, s.Line, firstLine(s),
				"Metrics carry no numeric target, so the launch review has nothing to compare against.",
				"Give each metric a numeric target, for example from 40 percent to 55 percent.")
		}
		if !containsAny(lower, "baseline", "currently", "today", "from ") {
			add("metrics-no-baseline", model.Major, model.KindMetrics, s.Line, firstLine(s),
				"No baseline is stated, so movement after launch cannot be attributed to this release.",
				"Record the current value of each metric and the period it was measured over.")
		}
		if !containsAny(lower, "week", "month", "quarter", "within", "by ", "days", "window") {
			add("metrics-no-timeframe", model.Minor, model.KindMetrics, s.Line, firstLine(s),
				"No measurement window, so the metric can be declared met whenever it happens to peak.",
				"State the window, for example measured over the 28 days after full rollout.")
		}
	}

	// Acceptance criteria: presence, Given When Then shape,
	// untestable wording, and at least one negative path.
	if s := doc.Section(model.KindAcceptance); s != nil && s.Words >= 12 {
		if len(s.Bullets) == 0 {
			add("acceptance-no-criteria", model.Blocker, model.KindAcceptance, s.Line, firstLine(s),
				"Acceptance criteria exist as prose with no testable statements.",
				"Write each criterion as a bullet in Given When Then form.")
		} else {
			gwt := 0
			negative := false
			for _, b := range s.Bullets {
				lower := strings.ToLower(b)
				if strings.Contains(lower, "given") && strings.Contains(lower, "when") && strings.Contains(lower, "then") {
					gwt++
				}
				if containsAny(lower, "error", "invalid", "denied", "empty", "fail", "reject", "blocked") {
					negative = true
				}
			}
			if gwt*2 < len(s.Bullets) {
				add("acceptance-not-gwt", model.Major, model.KindAcceptance, s.Line, s.Bullets[0],
					fmt.Sprintf("Only %d of %d criteria use Given When Then form. The rest need interpretation before they can be tested.", gwt, len(s.Bullets)),
					"Rewrite each criterion as Given a starting state, When an action happens, Then an observable result.")
			}
			if !negative {
				add("acceptance-no-negative", model.Minor, model.KindAcceptance, s.Line, s.Bullets[0],
					"Every criterion describes the happy path. Error behaviour will be invented during the build.",
					"Add at least one criterion for invalid input, denied access, or a failed dependency.")
			}
		}
		for j, line := range s.Lines {
			if terms := matchTerms(line, untestableTerms); len(terms) > 0 {
				add("untestable-criterion", model.Major, model.KindAcceptance, s.Line+1+j, line,
					fmt.Sprintf("Criterion uses untestable wording (%s) with no threshold to assert.", strings.Join(terms, ", ")),
					"Replace the adjective with a measurable threshold, for example a latency budget, an error rate, or an exact message.")
			}
		}
	}

	// Edge case coverage across the standard failure shapes.
	if s := doc.Section(model.KindEdgeCases); s != nil && s.Words >= 12 {
		lower := strings.ToLower(s.Text)
		var missing []string
		for _, cat := range edgeCategories {
			if !containsAny(lower, cat.Words...) {
				missing = append(missing, cat.Name)
			}
		}
		if len(missing) > 4 {
			add("edge-coverage", model.Minor, model.KindEdgeCases, s.Line, firstLine(s),
				fmt.Sprintf("Edge cases cover %d of %d standard failure shapes. Missing: %s.",
					len(edgeCategories)-len(missing), len(edgeCategories), strings.Join(missing, ", ")),
				"Add a bullet for each missing shape stating the user visible behaviour.")
		}
	}

	// Dependencies need owners and a fallback.
	if s := doc.Section(model.KindDependencies); s != nil && s.Words >= 12 {
		lower := strings.ToLower(s.Text)
		if !containsAny(lower, "owner", "team", "owned by", "@") {
			add("dependencies-no-owner", model.Minor, model.KindDependencies, s.Line, firstLine(s),
				"No dependency names an owner, so the first outage has no one to call.",
				"Name the owning team or person next to each dependency.")
		}
		if !containsAny(lower, "fallback", "plan b", "unavailable", "degrade", "cached", "retry") {
			add("dependencies-no-fallback", model.Minor, model.KindDependencies, s.Line, firstLine(s),
				"No fallback is described for a dependency outage.",
				"State what the user sees and what still works when each dependency is down.")
		}
	}

	// Risks without mitigation are just worries.
	if s := doc.Section(model.KindRisks); s != nil && s.Words >= 12 {
		lower := strings.ToLower(s.Text)
		if !containsAny(lower, "mitigat", "fallback", "monitor", "rollback", "early warning", "contingency") {
			add("risks-no-mitigation", model.Major, model.KindRisks, s.Line, firstLine(s),
				"Risks are listed with no mitigation, monitoring, or contingency for any of them.",
				"Pair each risk with a mitigation and the signal that tells you it is happening.")
		}
	}

	// Privacy completeness when personal data is in play.
	full := strings.ToLower(strings.Join(doc.Lines, "\n"))
	collects := containsAny(full, "personal data", "email address", "location data",
		"payment", "health data", "phone number", "user data", "collect")
	if s := doc.Section(model.KindPrivacy); s != nil && s.Words >= 12 && collects {
		lower := strings.ToLower(s.Text)
		var missing []string
		if !containsAny(lower, "retention", "retain", "kept for", "stored for") {
			missing = append(missing, "retention period")
		}
		if !containsAny(lower, "consent", "opt in", "opt-in", "permission") {
			missing = append(missing, "consent")
		}
		if !containsAny(lower, "delete", "deletion", "erase", "removal") {
			missing = append(missing, "deletion path")
		}
		if len(missing) > 0 {
			add("privacy-incomplete", model.Major, model.KindPrivacy, s.Line, firstLine(s),
				fmt.Sprintf("Personal data is collected but the privacy section omits: %s.", strings.Join(missing, ", ")),
				"State what is collected, the consent basis, how long it is retained, and how a user deletes it.")
		}
	}

	// Rollout needs phasing, monitoring, and rollback.
	if s := doc.Section(model.KindRollout); s != nil && s.Words >= 12 {
		lower := strings.ToLower(s.Text)
		if !containsAny(lower, "rollback", "revert", "kill switch", "disable", "turn off") {
			add("rollout-no-rollback", model.Major, model.KindRollout, s.Line, firstLine(s),
				"No rollback path. A bad launch becomes a forward fix under pressure.",
				"Name the rollback trigger, the mechanism (flag, revert, kill switch), and who can pull it.")
		}
		if !containsAny(lower, "phased", "gradual", "beta", "pilot", "staged", "flag", "percent", "%") {
			add("rollout-no-phasing", model.Minor, model.KindRollout, s.Line, firstLine(s),
				"Rollout reads as all at once with no phased exposure.",
				"Stage exposure by percentage or cohort with a hold point between stages.")
		}
		if !containsAny(lower, "monitor", "dashboard", "alert", "watch", "error rate") {
			add("rollout-no-monitoring", model.Minor, model.KindRollout, s.Line, firstLine(s),
				"No monitoring is named for the rollout window.",
				"Name the dashboard and alert thresholds watched during each stage.")
		}
	}

	// Document hygiene: owner and status.
	if !containsAny(full, "owner", "author", "dri", "product manager") {
		add("no-owner", model.Minor, model.KindOverview, 0, "",
			"No document owner is named, so open questions have no home.",
			"Add an owner line at the top with the accountable product manager.")
	}
	if !containsAny(full, "status", "version", "last updated", "updated:") {
		add("no-status", model.Minor, model.KindOverview, 0, "",
			"No status or version line, so readers cannot tell a draft from an approved spec.",
			"Add status, version, and last updated date under the title.")
	}

	sort.SliceStable(issues, func(i, j int) bool {
		return severityRank(issues[i].Severity) < severityRank(issues[j].Severity)
	})
	return score(doc, issues)
}

// score applies capped per rule deductions so one repeated flaw
// cannot zero an otherwise sound document, and a single blocker
// cannot hide inside a high average.
func score(doc *model.Document, issues []model.Issue) *model.Report {
	weights := map[model.Severity]int{model.Blocker: 12, model.Major: 6, model.Minor: 2}
	caps := map[string]int{
		"vague-language": 10, "placeholder": 24, "untestable-criterion": 18,
	}
	spent := map[string]int{}
	rep := &model.Report{Title: doc.Title, Words: doc.Words, Issues: issues}
	deduction := 0
	for _, is := range issues {
		switch is.Severity {
		case model.Blocker:
			rep.Blockers++
		case model.Major:
			rep.Majors++
		case model.Minor:
			rep.Minors++
		}
		cap := caps[is.Rule]
		if cap == 0 {
			cap = weights[is.Severity] * 3
		}
		if spent[is.Rule] >= cap {
			continue
		}
		d := weights[is.Severity]
		if spent[is.Rule]+d > cap {
			d = cap - spent[is.Rule]
		}
		spent[is.Rule] += d
		deduction += d
	}
	rep.Score = 100 - deduction
	if rep.Score < 0 {
		rep.Score = 0
	}
	switch {
	case rep.Score >= 90:
		rep.Grade = "A"
	case rep.Score >= 75:
		rep.Grade = "B"
	case rep.Score >= 60:
		rep.Grade = "C"
	case rep.Score >= 40:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
	switch {
	case rep.Score >= 85 && rep.Blockers == 0:
		rep.Verdict = "ready"
	case rep.Score >= 60:
		rep.Verdict = "ready with fixes"
	default:
		rep.Verdict = "not ready"
	}
	for _, kind := range append(append([]string{}, model.RequiredKinds...), model.KindOutOfScope) {
		cov := model.Coverage{Kind: kind, Status: "missing"}
		if s := doc.Section(kind); s != nil {
			cov.Words = s.Words
			cov.Status = "present"
			if s.Words < 12 {
				cov.Status = "thin"
			}
		}
		rep.Coverage = append(rep.Coverage, cov)
	}
	if rep.Issues == nil {
		rep.Issues = []model.Issue{}
	}
	return rep
}

func severityRank(s model.Severity) int {
	switch s {
	case model.Blocker:
		return 0
	case model.Major:
		return 1
	default:
		return 2
	}
}

// matchTerms returns the listed terms present in a line as whole
// words or phrases, in list order.
func matchTerms(line string, terms []string) []string {
	lower := " " + strings.ToLower(line) + " "
	var found []string
	for _, term := range terms {
		if strings.Contains(lower, " "+term+" ") || strings.Contains(lower, " "+term+",") ||
			strings.Contains(lower, " "+term+".") || strings.Contains(lower, " "+term+";") {
			found = append(found, term)
		}
	}
	return found
}

func sectionAt(doc *model.Document, line int) string {
	kind := model.KindOverview
	for _, s := range doc.Sections {
		if s.Line <= line {
			kind = s.Kind
		}
	}
	return kind
}

func firstLine(s *model.Section) string {
	for _, line := range s.Lines {
		if strings.TrimSpace(line) != "" {
			return line
		}
	}
	return s.Title
}

func trimEvidence(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 140 {
		s = s[:137] + "..."
	}
	return s
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
