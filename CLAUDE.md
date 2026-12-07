# CLAUDE.md

The project guidance lives in one place, shared by every coding agent:

@AGENTS.md

## Claude Code specifics

- Pushing or merging to `main` deploys to production. Commit and push only when
  asked, and never push to `main` without the owner saying so.
- Prefer the `make` targets in AGENTS.md over ad-hoc commands; they carry the
  right environment (test database URL, build flags).
- When stopping a local test server, kill it by process id. A `pkill -f` pattern
  that matches the shell's own command line kills the shell.
- Long suites (`make e2e`, about six minutes; `make test-go`, about two) are
  good candidates for a background run.
