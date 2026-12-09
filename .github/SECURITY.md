# Security policy

## Reporting a vulnerability

Please report a vulnerability **privately**, not in a public issue, pull
request or discussion.

- Preferred: on GitHub, open the repository's **Security** tab and choose
  **Report a vulnerability** (private vulnerability reporting).
- Or write to **contact@koinedidasko.com**.

Please include what you found, how to reproduce it, and what an attacker could
do with it. If the report concerns the running site, <https://koinedidasko.com>,
say so; do not test against other people's accounts, do not run automated
scanners or denial-of-service tests against it, and stop as soon as you have
shown the problem.

This is a small project with one maintainer. You can expect an acknowledgement
within a week and an honest assessment after that; a fix for a confirmed
problem is released as soon as it is ready, and you are credited in the
release notes unless you prefer otherwise. There is no bug bounty.

## Supported versions

Only the current `main` branch, which is what runs at koinedidasko.com, is
supported. There are no maintained release branches.

## What is in scope

The application in this repository: sign-in by emailed link, sessions, the
learning API, the web interface and the deployment configuration. The controls
that exist, each with the test that covers it, are listed in
[`docs/SECURITY.md`](../docs/SECURITY.md).

Not security issues, though still welcome as ordinary issues: mistakes in the
Greek content, missing features, and anything that requires a compromised
device or browser.
