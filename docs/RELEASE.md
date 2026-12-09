# Release process (pre-1.0)

1. Tests green on `main` (CI).
2. Update `CHANGELOG.md` — move `[unreleased]` items under the new
   version, date it.
3. Tag: `git tag v0.x.0 && git push --tags`.
4. CI (or `goreleaser` locally via `make release`) builds the
   static binary and the Docker image.
5. Announce: what upgraded-surface changed (schema, API, webhook
   payloads) so operators can plan.

Versioning until 1.0: minor bumps for features, patch bumps for
fixes, no compatibility promises across minors — but schema and
webhook changes always get a CHANGELOG entry and a migration note
in [OPERATIONS.md](OPERATIONS.md).
