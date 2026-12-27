# prdcheck

Product requirements document reviewer in Go with a readiness
score, section coverage, and a concrete fix for every finding.
Standard library only, no network calls, no keys.

Live demo: https://mekala27-45.github.io/prdcheck/

A PRD usually fails in predictable places. The metrics have no
baseline, the acceptance criteria say the page should feel fast,
the rollout section never mentions rollback, and the privacy
questions arrive during the build instead of before it. prdcheck
reads the Markdown, classifies each section by heading, runs the
checks a senior reviewer runs, and returns a readiness score with
evidence lines and fix suggestions an author can apply directly.

## What it checks

- Section coverage for goals, users, scope, metrics, acceptance
  criteria, edge cases, dependencies, risks, privacy, rollout, and
  out of scope, with heading aliases recognised (KPIs, non-goals,
  definition of done, failure modes, launch plan, and more).
  Missing sections are blockers or majors by kind, and a section
  under 12 words counts as thin rather than present.
- Measurable goals and metrics. Goals need a number, percentage, or
  date. Metrics need a numeric target, a stated baseline, and a
  measurement window.
- Testable acceptance criteria. Criteria should use Given When Then
  form, include at least one negative path, and avoid untestable
  wording such as fast, seamless, or properly with no threshold.
- Vague language across the document (soon, many, various, as
  needed, significantly, and similar) plus placeholder text such as
  TBD or TODO, which is a blocker because the decision behind it is
  still open.
- Audience and scope discipline. An audience of everyone is flagged,
  and scope without a non-goals list is flagged before it becomes
  scope creep.
- Edge case coverage across eight standard failure shapes: empty
  state, errors, offline, permission denied, duplicates, limits,
  invalid input, and timeouts.
- Operational readiness. Dependencies need owners and a fallback,
  risks need mitigation, a privacy section that collects personal
  data must cover consent, retention, and deletion, and rollout
  needs phasing, monitoring, and a rollback path.
- Document hygiene: a named owner and a status or version line.

## How readiness is scored

The score starts at 100. Blockers deduct 12, majors 6, minors 2,
with per rule caps so twenty vague lines cannot zero an otherwise
sound document and one repeated flaw cannot hide the rest. Grades
run A to F. The verdict is ready at 85 or above with no blockers,
ready with fixes at 60 or above, and not ready below that. A single
blocker caps the verdict no matter how high the score sits.

## Usage

```sh
go run ./cmd/prdcheck demo
go run ./cmd/prdcheck eval
go run ./cmd/prdcheck review examples/strong-prd.md
go run ./cmd/prdcheck review examples/weak-prd.md --format md
go run ./cmd/prdcheck review path/to/prd.md --out reports --min-score 85
cat prd.md | go run ./cmd/prdcheck review - --format json
```

Formats are text, Markdown, escaped HTML with no scripts, and JSON.
The out directory writes report.md, report.html, and report.json.
Exit codes: 0 reviewed and at or above the minimum score, 1 below
the minimum score or an evaluation gate failed, 2 input refused or
bad flags. Empty, binary, heading free, or under 40 word input is
refused with every problem listed instead of a partial review.

## Sample results

- Strong sample (Saved Search Alerts): readiness 100, grade A,
  verdict ready, no issues.
- Medium sample (Team Inbox Routing): readiness 72, grade C,
  verdict ready with fixes, 4 majors and 2 minors, including a
  missing privacy section and no rollback path.
- Weak sample (Search Improvements): readiness 0, grade F, verdict
  not ready, 2 blockers, 13 majors, 11 minors, six sections
  missing.

## Architecture

Six internal packages: model holds shared types, parse classifies
Markdown sections and bullets, check runs the rules and scoring,
export renders text, Markdown, HTML, and JSON, sample holds the
three reference documents, and eval holds the labeled gates.
Decisions and tradeoffs are in docs/architecture.md.

## Limits

- Heading based classification. A section titled with none of the
  recognised aliases reads as other content, so the required
  section is reported missing even when prose covers it.
- Wording checks are lexical. A measurable claim phrased with a
  vague term still flags, and a precise sounding claim with a wrong
  number passes.
- No judgement of product strategy. The review covers whether the
  document can be built and measured, not whether it should be.

## Roadmap

- Table aware metrics parsing so baseline and target columns count.
- Cross section consistency, such as scope items with no acceptance
  criterion and metrics no goal mentions.
- Configurable required sections and severity weights per team.
