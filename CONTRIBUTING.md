# Contributing

pinghook is small and we want it to stay small. Read docs/decisions.md before proposing a change to anything it covers.

## Commits

- Prefix the subject with the package you changed, then an imperative
  summary: `check: add dns kind`, `config: reject duplicate target names`.
  Use `docs:` for documentation and `cmd/pinghook:` for the entry point.
- Put the reason in the body. The diff says what changed; the message says
  why. Decisions that are not obvious also go in docs/decisions.md.
- Undo a change with `git revert` and say why in the message. Do not rewrite
  history on `main`.

## Before you push

- `gofmt -l .` prints nothing.
- `go vet ./...` is clean.
- `go test ./...` passes. We have no CI yet, so this is on you.

## Reviews

Every change goes through a pull request and needs one approving review (see
CODEOWNERS). Short-lived feature branches are merged with `git merge --no-ff`
so the branch stays visible in the history.

## Enums

Check kinds and severities are closed sets with a `Parse` function. Adding or
removing a value needs a decision entry, a README update, and a test that the config loader
accepts or rejects it.

## Package boundaries

`check` must not know about alerting and `notify` must not import `check`.
If a change needs one to know about the other, the glue belongs in
`monitor`.
