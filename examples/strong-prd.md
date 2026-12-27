# Saved Search Alerts

Owner: Priya Nair, product manager. Status: approved. Version 3.
Last updated: 2026-12-18.

## Overview

Shoppers who save a search today must re-run it by hand to spot new
listings. In the November survey, 61 percent of savers said they
checked back at least twice a week and 34 percent missed a listing
that sold before their next check.

## Goals

Raise the share of saved searches that lead to a purchase within
14 days from 40 percent to 55 percent in the first quarter after
launch, and cut manual re-checks per saver from 3.1 to 1.2 per week.

## Users

- Repeat buyers hunting scarce items, checking saved searches daily
  and losing listings to faster buyers.
- Price watchers who save a search and wait for a drop under a
  ceiling they set at save time.
- Sellers are not served in this release; seller alerts stay manual.

## Scope

- Save a search with filters, a price ceiling, and an alert toggle.
- Email and push alert when a new listing matches every filter.
- Alert history page showing matches from the past 30 days.
- Pause, resume, and delete controls on each saved search.

## Out of scope

- Seller side alerts and price drop alerts on watched items.
- SMS delivery and alerts for searches saved before this release.

## Success metrics

Baseline: 40 percent of saved searches lead to a purchase within
14 days, measured over the 28 days before launch. Target: 55 percent
within 28 days after full rollout. Guardrail: alert unsubscribe rate
stays under 2 percent per month and spam complaints under 0.1 percent.

## Acceptance criteria

- Given a saved search with alerts on, When a listing matches every
  filter, Then an alert is sent within 5 minutes of the listing
  going live.
- Given a listing above the price ceiling, When it matches the other
  filters, Then no alert is sent and the match is logged as filtered.
- Given an invalid email address on the account, When an alert
  triggers, Then the alert is held, the account page shows an error,
  and the user is asked to confirm a new address.
- Given a paused saved search, When a matching listing appears, Then
  no alert is sent until the user resumes the search.
- Given a user without permission for push notifications, When they
  enable alerts, Then email stays on and the push toggle shows the
  denied state with a link to system settings.

## Edge cases

- Empty state: a saved search with zero matches shows the filters
  and a prompt to widen them instead of a blank page.
- Error handling: if the matching service fails, alerts queue and
  send after recovery with the original match time shown.
- Offline: a phone with no network connection receives the push on
  reconnect and the email copy is already in the inbox.
- Permission denied: revoked push permission falls back to email
  only and the settings page records the change.
- Duplicate listings from the same seller collapse into one alert
  even when posted twice within an hour.
- Limits: a user may hold at most 50 saved searches; saving beyond
  the maximum shows the limit message and keeps existing searches.
- Invalid input: a price ceiling of zero or a negative number is
  rejected with a field level message before saving.
- Timeout: a matching run slower than 10 minutes raises an alert to
  the on call rotation and marks affected searches as delayed.

## Dependencies

- Listing index service, owner: search platform team. Fallback: if
  the index is unavailable, matching pauses and alerts queue rather
  than sending stale matches.
- Email delivery provider, owner: lifecycle team. Fallback: queued
  sends retry for 24 hours, then the alert lands in the history page
  only.

## Risks

- Alert fatigue drives unsubscribes. Mitigation: one digest cap of
  3 alerts per day per user, monitored on the launch dashboard with
  an early warning threshold at 1.5 percent unsubscribe rate.
- Matching lag during peak listing hours. Mitigation: queue depth
  alarm at 5 minutes and a contingency to shed price watcher alerts
  before repeat buyer alerts.

## Privacy

We collect the account email address and saved filter values to send
alerts. Consent is the explicit alert toggle per saved search.
Retention: filter values are kept while the search exists and for
30 days after deletion. Deletion: deleting a saved search erases
its filters and alert history within 7 days, and account deletion
removes every saved search.

## Rollout

Phased rollout behind a feature flag: 5 percent of savers in week
one, 25 percent in week two, 100 percent in week four if guardrails
hold. The launch dashboard tracks alert latency, unsubscribe rate,
and error rate with alerts to the on call rotation. Rollback: the
kill switch disables new alert sends within 1 minute while saved
searches keep recording matches.
