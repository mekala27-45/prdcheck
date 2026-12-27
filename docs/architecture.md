# prdcheck architecture

## Shape

The review is a straight pipeline with no state between runs:

1. parse turns Markdown text into a Document: title, sections
   classified by heading, bullets with wrapped lines joined, word
   counts, and line numbers for evidence.
2. check runs independent rules over the Document and collects
   issues, each with rule name, severity, section, evidence line,
   message, and a concrete fix.
3. Scoring applies capped per rule deductions and derives grade,
   verdict, and section coverage.
4. export renders the report as text, Markdown, HTML, or JSON.

Rules never mutate the document and never depend on each other, so
a new rule is one block in check plus one labeled gate in eval.

## Decisions

Heading classification over keyword search. A PRD is a structured
document, and where a claim sits matters: a number in the metrics
section is a target, the same number in the overview is context.
Aliases are matched in specificity order, so out of scope wins over
scope and acceptance wins over goals. The cost is that an inventive
heading reads as other content; the coverage report makes that
visible instead of silently passing.

Refusal over partial review. Empty, binary, heading free, or very
short input is refused with every problem listed. A readiness score
computed from a document the parser could not structure would be a
false signal in a pipeline gate.

Capped deductions. Blockers deduct 12, majors 6, minors 2, but each
rule has a cap. Without caps, a draft with thirty vague lines scores
the same as a draft missing half its sections, and the score stops
ranking documents. With caps, the score still drops for repetition
while structural gaps dominate.

Blockers cap the verdict. A document scoring 88 with one placeholder
is not ready, because the placeholder marks an open decision. The
verdict therefore requires both the score threshold and zero
blockers for ready.

Lexical wording checks with a conservative term list. Every vague
term on the list has a measurable replacement, and terms that are
often legitimate (new, first, key) are excluded. Acceptance
criteria get a stricter list because a criterion is a test contract:
properly and correctly are fine in prose and useless in an
assertion.

Evidence on every issue. Each finding quotes the line that triggered
it and names the section, so an author can jump straight to the fix.
Section level findings quote the first content line.

## Tradeoffs

- No natural language understanding. Contradictions between sections
  and strategy quality are out of reach for lexical rules and are
  left to human review.
- Wrapped bullet joining uses indentation. A bullet continued at
  column zero reads as prose, which can split a Given When Then
  criterion. Indented continuation is the Markdown convention, so
  the parser follows it.
- Severity weights are fixed. Teams with different bars can gate on
  the minimum score flag today; configurable weights are on the
  roadmap.
