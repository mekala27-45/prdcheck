// Package eval runs labeled gates over the sample PRDs and crafted
// documents. Each gate states the expected finding exactly, so a
// rule change that alters a verdict fails loudly.
package eval

import (
	"fmt"
	"strings"

	"github.com/mekala27-45/prdcheck/internal/check"
	"github.com/mekala27-45/prdcheck/internal/export"
	"github.com/mekala27-45/prdcheck/internal/model"
	"github.com/mekala27-45/prdcheck/internal/parse"
	"github.com/mekala27-45/prdcheck/internal/sample"
)

// Gate is one labeled expectation.
type Gate struct {
	Name   string
	Pass   bool
	Detail string
}

func review(text string) *model.Report {
	doc, err := parse.Parse(text)
	if err != nil {
		return nil
	}
	return check.Review(doc)
}

func rules(rep *model.Report) map[string]int {
	counts := map[string]int{}
	if rep != nil {
		for _, is := range rep.Issues {
			counts[is.Rule]++
		}
	}
	return counts
}

func missingKinds(rep *model.Report) []string {
	var kinds []string
	for _, c := range rep.Coverage {
		if c.Status == "missing" {
			kinds = append(kinds, c.Kind)
		}
	}
	return kinds
}

// Run executes every gate and returns them in order.
func Run() []Gate {
	var gates []Gate
	add := func(name string, pass bool, detail string) {
		gates = append(gates, Gate{Name: name, Pass: pass, Detail: detail})
	}

	strong := review(sample.Strong)
	medium := review(sample.Medium)
	weak := review(sample.Weak)

	add("strong-ready", strong != nil && strong.Verdict == "ready" && strong.Blockers == 0 && strong.Score >= 90,
		fmt.Sprintf("score %d grade %s verdict %s blockers %d", strong.Score, strong.Grade, strong.Verdict, strong.Blockers))
	add("strong-no-issues", strong != nil && len(strong.Issues) == 0,
		fmt.Sprintf("%d issues", len(strong.Issues)))
	add("weak-not-ready", weak != nil && weak.Verdict == "not ready" && weak.Score < 40,
		fmt.Sprintf("score %d verdict %s", weak.Score, weak.Verdict))
	wantMissing := "edge cases,dependencies,risks,privacy,rollout,out of scope"
	add("weak-missing-sections", weak != nil && strings.Join(missingKinds(weak), ",") == wantMissing,
		"missing: "+strings.Join(missingKinds(weak), ","))
	wr := rules(weak)
	add("weak-placeholder", wr["placeholder"] == 1, fmt.Sprintf("%d placeholder issues", wr["placeholder"]))
	add("weak-metrics", wr["metrics-no-target"] == 1 && wr["metrics-no-baseline"] == 1 && wr["metrics-no-timeframe"] == 1,
		fmt.Sprintf("target %d baseline %d timeframe %d", wr["metrics-no-target"], wr["metrics-no-baseline"], wr["metrics-no-timeframe"]))
	add("weak-acceptance", wr["acceptance-not-gwt"] == 1 && wr["untestable-criterion"] >= 2 && wr["acceptance-no-negative"] == 1,
		fmt.Sprintf("not-gwt %d untestable %d no-negative %d", wr["acceptance-not-gwt"], wr["untestable-criterion"], wr["acceptance-no-negative"]))
	add("weak-audience-and-goals", wr["users-generic"] == 1 && wr["goals-no-measure"] == 1 && wr["scope-no-nongoals"] == 1,
		fmt.Sprintf("generic %d goals %d nongoals %d", wr["users-generic"], wr["goals-no-measure"], wr["scope-no-nongoals"]))
	add("medium-middle", medium != nil && medium.Score > weak.Score && medium.Score < strong.Score,
		fmt.Sprintf("weak %d medium %d strong %d", weak.Score, medium.Score, strong.Score))
	mr := rules(medium)
	add("medium-gaps", mr["missing-section"] == 1 && mr["rollout-no-rollback"] == 1 && mr["untestable-criterion"] == 2,
		fmt.Sprintf("missing %d rollback %d untestable %d", mr["missing-section"], mr["rollout-no-rollback"], mr["untestable-criterion"]))

	// Heading classification across alias spellings.
	aliases := map[string]string{
		"Success Metrics": model.KindMetrics, "KPIs": model.KindMetrics,
		"Non-goals": model.KindOutOfScope, "Out of Scope": model.KindOutOfScope,
		"Target Users": model.KindUsers, "Personas": model.KindUsers,
		"Definition of Done": model.KindAcceptance, "Failure Modes": model.KindEdgeCases,
		"Launch Plan": model.KindRollout, "Data Handling": model.KindPrivacy,
		"Open Questions": model.KindRisks, "Objectives": model.KindGoals,
	}
	aliasOK := true
	for title, want := range aliases {
		if parse.Classify(title) != want {
			aliasOK = false
		}
	}
	add("heading-aliases", aliasOK, fmt.Sprintf("%d alias headings classified", len(aliases)))

	// Thin section, privacy incompleteness, edge coverage.
	thin := review("# T\n\nOwner: A. Status: draft. Version 1. This document describes a reporting feature for finance teams who close the books every month.\n\n## Goals\n\nGrow.\n\n## Users\n\n- Admins who run weekly reports for finance teams across regions and reconcile accounts at month end.\n")
	add("thin-section", rules(thin)["thin-section"] == 1,
		fmt.Sprintf("%d thin issues", rules(thin)["thin-section"]))

	privacy := review("# T\n\nOwner: A. Status: draft. Version 1. This document describes receipt delivery for account holders across every plan tier we sell today.\n\n## Privacy\n\nWe collect the email address of every account holder to send receipts and product notices each week of the year.\n")
	add("privacy-incomplete", rules(privacy)["privacy-incomplete"] == 1,
		fmt.Sprintf("%d privacy issues", rules(privacy)["privacy-incomplete"]))

	edge := review("# T\n\nOwner: A. Status: draft. Version 1. This document describes the search results page for shoppers browsing the catalogue on mobile and desktop devices.\n\n## Edge cases\n\n- Empty results show a prompt.\n- Errors show a retry button for the user.\n")
	edgeMsg := ""
	for _, is := range edge.Issues {
		if is.Rule == "edge-coverage" {
			edgeMsg = is.Message
		}
	}
	add("edge-coverage", strings.Contains(edgeMsg, "offline or network loss") && strings.Contains(edgeMsg, "duplicate input"),
		edgeMsg)

	// Vague deduction cap: twenty vague lines cost at most 10 points
	// from that rule.
	var vb strings.Builder
	vb.WriteString("# T\n\nOwner: A. Status: draft. Version 1.\n\n## Overview\n\n")
	for i := 0; i < 20; i++ {
		vb.WriteString("This part should be fast and seamless for many users.\n")
	}
	vague := review(vb.String())
	clean := review(strings.ReplaceAll(vb.String(),
		"This part should be fast and seamless for many users.",
		"This part ships in the March release for the billing cohort."))
	add("vague-cap", rules(vague)["vague-language"] == 20 && clean.Score-vague.Score <= 10,
		fmt.Sprintf("%d vague issues, deduction %d points", rules(vague)["vague-language"], clean.Score-vague.Score))

	// Refusals list every problem.
	_, errEmpty := parse.Parse("   \n")
	_, errNoHead := parse.Parse(strings.Repeat("word ", 60))
	_, errBinary := parse.Parse("# T\n\n\x00\x01 binary payload with enough words to pass the floor check here now today please review this document carefully.\n")
	add("refusals", errEmpty != nil && errNoHead != nil && errBinary != nil,
		"empty, heading free, and binary input refused")

	// HTML export escapes document text and carries no scripts.
	xss := review("# T <script>alert(1)</script>\n\nOwner: A. Status: draft. Version 1. This document describes the signup flow for new accounts created through the marketing site and partner referrals.\n\n## Goals\n\nGrow signups from 100 to 200 per week within one quarter of launch.\n")
	htmlOut := export.HTML(xss)
	add("export-escaping", strings.Contains(htmlOut, "&lt;script&gt;") && !strings.Contains(htmlOut, "<script>alert"),
		"script tag escaped in HTML report")

	// Determinism: the same input reviews byte identical twice.
	j1, _ := export.JSON(review(sample.Medium))
	j2, _ := export.JSON(review(sample.Medium))
	add("determinism", j1 == j2 && j1 != "", "identical JSON across runs")

	// Coverage lists every required section plus out of scope.
	add("coverage-shape", len(strong.Coverage) == len(model.RequiredKinds)+1,
		fmt.Sprintf("%d coverage rows", len(strong.Coverage)))

	return gates
}
