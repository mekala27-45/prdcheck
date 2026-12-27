package parse

import (
	"strings"
	"testing"

	"github.com/mekala27-45/prdcheck/internal/model"
	"github.com/mekala27-45/prdcheck/internal/sample"
)

func TestParseStrongSections(t *testing.T) {
	doc, err := Parse(sample.Strong)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Saved Search Alerts" {
		t.Fatalf("title %q", doc.Title)
	}
	for _, kind := range model.RequiredKinds {
		if doc.Section(kind) == nil {
			t.Fatalf("missing section kind %s", kind)
		}
	}
	if doc.Section(model.KindOutOfScope) == nil {
		t.Fatal("out of scope not classified")
	}
	acc := doc.Section(model.KindAcceptance)
	if len(acc.Bullets) != 5 {
		t.Fatalf("acceptance bullets %d", len(acc.Bullets))
	}
	for _, b := range acc.Bullets {
		lower := strings.ToLower(b)
		if !strings.Contains(lower, "given") || !strings.Contains(lower, "then") {
			t.Fatalf("wrapped bullet lost text: %q", b)
		}
	}
}

func TestClassifyAliases(t *testing.T) {
	cases := map[string]string{
		"Success Metrics":    model.KindMetrics,
		"Non-Goals":          model.KindOutOfScope,
		"Scope":              model.KindScope,
		"Edge Cases":         model.KindEdgeCases,
		"Privacy & Security": model.KindPrivacy,
		"Release Plan":       model.KindRollout,
		"Appendix":           model.KindOther,
	}
	for title, want := range cases {
		if got := Classify(title); got != want {
			t.Errorf("Classify(%q) = %s, want %s", title, got, want)
		}
	}
}

func TestRefusals(t *testing.T) {
	for name, text := range map[string]string{
		"empty":       "  \n",
		"no headings": strings.Repeat("word ", 60),
		"too short":   "# T\n\n## Goals\n\nGrow signups.\n",
		"binary":      "# T\n\n\x00 payload " + strings.Repeat("word ", 50),
	} {
		if _, err := Parse(text); err == nil {
			t.Errorf("%s input was not refused", name)
		}
	}
}

func TestCheckboxAndNumberedBullets(t *testing.T) {
	text := "# T\n\nOwner: A. Status: draft. Version 1. This document describes the onboarding checklist for new workspace admins joining the product for the first time this quarter.\n\n## Scope\n\n- [ ] Invite flow for admins\n1. Billing setup step\n* Audit log export\n"
	doc, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	scope := doc.Section(model.KindScope)
	if scope == nil || len(scope.Bullets) != 3 {
		t.Fatalf("bullets %+v", scope)
	}
	if scope.Bullets[0] != "Invite flow for admins" {
		t.Fatalf("checkbox text %q", scope.Bullets[0])
	}
}
