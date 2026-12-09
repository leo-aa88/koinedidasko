## What this changes

<!-- One or two sentences: what a learner or a developer will notice. Link the issue it closes, e.g. "Closes #12". -->

## Why

<!-- The problem this solves. For a teaching change, say what was hard or confusing for a learner. -->

## How it was checked

<!-- Tick what you actually ran and paste the last line of its output. Do not tick a check you did not run. -->

- [ ] `make lint test-go` (Go code)
- [ ] `make test-frontend` (frontend)
- [ ] `make build e2e` (anything a learner sees end to end)
- [ ] `make content-build content-validate` (content), with the regenerated `content/bundle/` committed

## Checklist

- [ ] No Greek was typed from memory: forms, verses and counts come from the pinned corpus or are flagged as unattested in the content
- [ ] Nothing was marked as reviewed in `content/authoring/editorial-review.json`; an uncertain point of Greek was added there as an open question
- [ ] A question payload reveals nothing about its answer before it is submitted
- [ ] No new pass condition, session kind, separate learning path or second mastery system
- [ ] After a change to a request or response type: `make api-generate`, with `openapi.json` and `frontend/src/api/generated/` committed
- [ ] A schema change is a new versioned migration that only rolls forward
- [ ] No secrets, email addresses or tokens in code, logs, tests or screenshots
- [ ] A decision that departs from `TDD.md` is recorded as an ADR in `docs/adr/`

<!-- Merging to `main` deploys to production. A maintainer merges. -->
