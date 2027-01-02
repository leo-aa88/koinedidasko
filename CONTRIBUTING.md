# Contributing to Koine Didasko

Thank you for your interest. Koine Didasko teaches the indicative verbs of New
Testament Greek, with participles being added ([ADR
0019](docs/adr/0019-participles.md)), and it is **a teaching engine, not a conjugation engine**:
when pedagogy and implementation convenience conflict, pedagogy wins; after
that, the simpler implementation.

By taking part you agree to the [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to help

- **Correct the Greek.** The content has not yet been reviewed by a
  specialist. If you read Koine Greek and see a wrong form, accent, gloss,
  translation or explanation, open a *Greek content correction* issue with a
  source we can check. This is the most valuable contribution right now.
- **Report a bug** or **ask a question** with the issue forms.
- **Propose a change** with a feature request before writing a large pull
  request, so that we agree on the idea first.
- **Report a vulnerability privately**: see the
  [security policy](.github/SECURITY.md). Never in a public issue.

## Getting set up

You need Go 1.26+, Node 24 and Docker. The README's
[Run it locally](README.md#run-it-locally) section has the details; in short:

```bash
make setup
```

```bash
make dev
```

No email is sent in development: the sign-in link is shown in the app.

## Before you open a pull request

Run the checks that cover your change and say in the pull request which ones
you ran. Do not report a check you did not run.

| You changed | Run |
| --- | --- |
| Go code | `make lint test-go` |
| The frontend | `make test-frontend` |
| Anything a learner sees end to end | `make build e2e` |
| Content (`content/authoring/`) | `make content-build content-validate`, and commit the regenerated `content/bundle/` |
| A request or response type | `make api-generate` with the server running, and commit `openapi.json` and `frontend/src/api/generated/` |

Then:

1. Work on a branch and open a pull request against `main`. Pull requests run
   every check and never deploy.
2. Keep a pull request to one subject. Explain what a learner or developer
   will notice, and why.
3. A maintainer reviews and merges. **Merging to `main` deploys to
   production**, so a pull request must be complete when it is merged.

## Rules that are easy to break

[`AGENTS.md`](AGENTS.md) is the full list, for people as much as for coding
agents. The ones that matter most:

**Greek content**

- Never invent Greek. Forms, verses and counts come from the pinned corpus
  (`make content-import`); nothing is typed from memory. If the New Testament
  does not attest something, the content says so.
- Never mark anything as reviewed. `content/authoring/editorial-review.json`
  records approvals by a named human reviewer. If you are unsure about a point
  of Greek, add an open question there.
- Passage translations are original. Do not copy a published modern Bible
  translation.
- Edit only `content/authoring/`; `content/corpus/` and `content/bundle/` are
  generated.

**Teaching**

- Nothing is tested before it is taught.
- The server is the authority: no answer key, and no hint of one, reaches the
  browser before an answer is submitted.
- One gate on progression: 70% or more right without a hint passes a lesson.
  No extra pass conditions, session kinds or separate learning paths.
- One idea per screen.
- Every regular lesson declares whether it practises its own verbs
  (`"verbs": "own"`) or every verb taught so far (`"taught"`). The engine
  never guesses (ADR 0017, ADR 0018).
  A lesson's `focus` lists every paradigm it teaches and no other.
- About a quarter of a review is read in New Testament verses (ADR 0015), as
  a goal that never costs a due target, the session's length or its filter.
- The table under the explanation of a pattern is derived from the validated
  forms (ADR 0014). Do not type Greek into the frontend or into a table.

**Security and data**

- Never log or commit email addresses, tokens, answers or secrets.
- A sign-in link is consumed only by an explicit POST, never by a GET.

A decision that departs from [`TDD.md`](TDD.md) is recorded as an ADR in
[`docs/adr/`](docs/adr/).

## Using AI coding tools

You are welcome to. You remain responsible for what you submit: read it, run
the checks yourself, and be especially careful with Greek, which language
models produce fluently and sometimes wrongly. `AGENTS.md` gives an agent the
project's rules.

## Licences

- The application code is licensed under the
  [GNU Affero General Public License v3.0](LICENSE). By contributing you agree
  that your contribution is licensed under the same terms.
- The Greek text and the word-level analyses come from openly licensed corpora
  (CC BY 4.0); see [`content/ATTRIBUTION.md`](content/ATTRIBUTION.md).
