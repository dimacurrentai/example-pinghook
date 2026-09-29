# Decisions

Short records of choices that are not obvious from the code. Newest last.
Reversing one means adding a new entry, not editing the old one.

## ADR-001: Standard library only, JSON config (2026-09-01)

Status: accepted. Recorded retroactively on 2026-09-29.

Context: pinghook is meant to be one static binary that anyone can build with
a stock Go toolchain. The obvious config format is YAML, which needs a
third-party parser. A line-oriented format avoids that but cannot express
per-target options cleanly.

Decision: no dependencies, and the config is JSON, decoded with
`DisallowUnknownFields`. Unknown fields and unknown values (check kinds,
severities) are a startup error. This is deliberate: a typo must never turn
a check off without anyone noticing.

Consequences: no comments in config files. Every new enum value needs a code
change, never just a config change.

## ADR-002: Severity has three levels; `critical` is rejected (2026-09-28)

Status: accepted.

Context: targets have a severity of `info`, `warn` or `page`. Only `page`
calls the webhook immediately; `warn` events are batched and sent every 10
minutes; `info` events are only logged. Dev proposed a fourth level,
`critical`, above `page` for "production is down" (commit "check: add
critical severity", reverted the next day).

Decision: no. `page` already means "wake someone up", and there is nothing
louder than that. A level above it would only mean "wake someone up harder",
and nobody could say what the on-call should do differently. Escalation when
a page is not acknowledged belongs in the webhook receiver, which knows about
acknowledgements; pinghook does not.

Consequences: severity stays a one-of-three enum. Anyone proposing a new level
should say what the receiver does differently for it.
