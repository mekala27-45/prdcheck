package check

import (
	"strings"
	"testing"

	"github.com/mekala27-45/prdcheck/internal/model"
	"github.com/mekala27-45/prdcheck/internal/parse"
	"github.com/mekala27-45/prdcheck/internal/sample"
)

func review(t *testing.T, text string) *model.Report {
	t.Helper()
	doc, err := parse.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return Review(doc)
}

func hasRule(rep *model.Report, rule string) bool {
	for _, is := range rep.Issues {
		if is.Rule == rule {
			return true
		}
	}
	return false
}

func TestStrongReady(t *testing.T) {
	rep := review(t, sample.Strong)
	if rep.Score != 100 || rep.Verdict != "ready" || len(rep.Issues) != 0 {
		t.Fatalf("score %d verdict %s issues %v", rep.Score, rep.Verdict, rep.Issues)
	}
}

func TestWeakNotReady(t *testing.T) {
	rep := review(t, sample.Weak)
	if rep.Verdict != "not ready" || rep.Blockers != 2 {
		t.Fatalf("verdict %s blockers %d score %d", rep.Verdict, rep.Blockers, rep.Score)
	}
	for _, rule := range []string{"placeholder", "metrics-no-target", "users-generic",
		"goals-no-measure", "untestable-criterion", "scope-no-nongoals"} {
		if !hasRule(rep, rule) {
			t.Errorf("weak sample missing rule %s", rule)
		}
	}
}

func TestMediumBetween(t *testing.T) {
	rep := review(t, sample.Medium)
	if rep.Score != 72 || rep.Verdict != "ready with fixes" {
		t.Fatalf("score %d verdict %s", rep.Score, rep.Verdict)
	}
}

func TestBlockerCapsVerdict(t *testing.T) {
	// A document with one placeholder and everything else present
	// must not review as ready even with a high score.
	text := strings.Replace(sample.Strong, "Version 3.", "Version 3. Launch date TBD.", 1)
	rep := review(t, text)
	if rep.Blockers != 1 || rep.Verdict == "ready" {
		t.Fatalf("blockers %d verdict %s score %d", rep.Blockers, rep.Verdict, rep.Score)
	}
}

func TestEveryIssueHasFix(t *testing.T) {
	for _, text := range []string{sample.Weak, sample.Medium} {
		rep := review(t, text)
		for _, is := range rep.Issues {
			if is.Fix == "" || is.Message == "" {
				t.Fatalf("issue without fix or message: %+v", is)
			}
		}
	}
}

func TestCoverageStatuses(t *testing.T) {
	rep := review(t, sample.Weak)
	missing := 0
	for _, c := range rep.Coverage {
		if c.Status == "missing" {
			missing++
		}
	}
	if missing != 6 {
		t.Fatalf("missing coverage rows %d", missing)
	}
}
